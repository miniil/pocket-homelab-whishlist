package server

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/abjelosevic88/pocket-homelab-wishlist/internal/familygift"
	"github.com/abjelosevic88/pocket-homelab-wishlist/internal/store"
)

func (s *Server) familyGiftAutoDelete(
	ctx context.Context,
	target familyGiftSyncView,
) {
	if !target.Options.Delete {
		return
	}

	s.familyGiftSyncMu.Lock()
	defer s.familyGiftSyncMu.Unlock()

	if s.familyGiftMissing == nil {
		s.familyGiftMissing =
			map[familyGiftScopeKey]map[int64]time.Time{}
	}

	key := target.key()
	missingByWish := s.familyGiftMissing[key]

	if missingByWish == nil {
		missingByWish = map[int64]time.Time{}
		s.familyGiftMissing[key] = missingByWish
	}

	listID := target.ListID
	familyGiftID := target.FamilyGiftID

	var uid int64

	err := s.store.DB.QueryRowContext(ctx, `
SELECT user_id
FROM lists
WHERE id = ?
  AND kind = 'mine'
  AND archived = 0
`, listID).Scan(&uid)

	if err != nil || uid != target.OwnerID {
		clear(missingByWish)
		return
	}

	account, err := s.store.GetFamilyGiftAccount(ctx, uid)

	if err != nil ||
		account.FamilyGiftUserID != familyGiftID {
		clear(missingByWish)
		return
	}

	links, err := s.store.GetFamilyGiftListLinks(ctx, uid)

	if err != nil {
		clear(missingByWish)
		return
	}

	allowed := map[int64]bool{}

	for _, link := range links {
		if link.ListID == listID {
			allowed[link.FamilyGiftHouseID] = true
		}
	}

	if len(allowed) == 0 {
		clear(missingByWish)
		return
	}

	ownID, gifts, err :=
		s.familyGift.GetOwnGifts(ctx, uid)

	if err != nil || ownID != familyGiftID || gifts == nil {
		clear(missingByWish)
		return
	}

	remote := map[int64]familygift.Gift{}

	for _, gift := range gifts {
		remote[gift.ID] = gift
	}

	groupsVerified := false

	verifyGroups := func() bool {
		if groupsVerified {
			return true
		}

		id, houses, err :=
			s.familyGift.GetOwnHouses(ctx, uid)

		if err != nil || id != familyGiftID {
			return false
		}

		current := map[int64]bool{}

		for _, house := range houses {
			current[house.ID] = true
		}

		for id := range allowed {
			if !current[id] {
				return false
			}
		}

		groupsVerified = true
		return true
	}

	// Pocket -> Family Gift

	jobs, err := s.store.FamilyGiftDeleteJobs(
		ctx, uid, familyGiftID, listID,
	)

	if err != nil {
		return
	}

	for _, job := range jobs {
		var testState familyGiftEditState

		if json.Unmarshal(
			[]byte(job.Snapshot), &testState,
		) != nil ||
			!familyGiftDeletableTitle(testState.Title) {
			continue
		}

		if ctx.Err() != nil {
			return
		}

		gift, exists := remote[job.GiftID]

		if !verifyGroups() {
			return
		}

		if !exists {
			missing, err := s.familyGift.IsGiftMissing(
				ctx, uid, familyGiftID, job.GiftID,
			)

			if err == nil && missing {
				err = s.store.FinishFamilyGiftDelete(
					ctx, uid, familyGiftID, job.GiftID,
				)

				if err == nil {
					s.log.Info(
						"Family Gift outbound deletion confirmed",
						"gift_id", job.GiftID,
					)
				}
			}

			continue
		}

		if gift.Owner.ID != familyGiftID ||
			len(gift.ListHouseVisible) == 0 {
			continue
		}

		eligible := true

		for _, house := range gift.ListHouseVisible {
			if !allowed[house.ID] {
				eligible = false
				break
			}
		}

		if !eligible ||
			remoteGiftEditState(gift).snapshot() != job.Snapshot {
			s.log.Warn(
				"Family Gift deletion conflict",
				"gift_id", job.GiftID,
			)
			continue
		}

		err = s.familyGift.DeleteOwnGift(
			ctx, uid, familyGiftID, gift,
		)

		if err != nil {
			s.log.Warn(
				"Family Gift outbound deletion failed",
				"gift_id", job.GiftID,
				"err", err,
			)
			return
		}

		s.log.Info(
			"Family Gift outbound deletion sent",
			"gift_id", job.GiftID,
		)

		// Confirm on the next successful read.
		return
	}

	// Family Gift -> Pocket

	wishes, err := s.store.ListWishes(
		ctx, uid,
		store.WishFilter{
			ListID: listID,
			Status: store.StatusWanted,
		},
	)

	if err != nil {
		clear(missingByWish)
		return
	}

	for _, wish := range wishes {
		if !familyGiftDeletableTitle(wish.Title) {
			continue
		}

		if ctx.Err() != nil {
			return
		}

		state, err := s.store.GetFamilyGiftExportState(
			ctx, uid, familyGiftID, wish.ID,
		)

		if err != nil || state.GiftID <= 0 ||
			state.Pending || wish.Currency != "EUR" {
			delete(missingByWish, wish.ID)
			continue
		}

		if _, exists := remote[state.GiftID]; exists {
			delete(missingByWish, wish.ID)
			continue
		}

		base, err := s.store.GetFamilyGiftSyncBase(
			ctx, wish.ID,
		)

		snapshot := localGiftEditState(wish).snapshot()

		if err != nil || base == "" || base != snapshot {
			delete(missingByWish, wish.ID)
			s.log.Warn(
				"Family Gift inbound deletion conflict",
				"wish_id", wish.ID,
			)
			continue
		}

		firstSeen, seen := missingByWish[wish.ID]

		if !seen {
			missingByWish[wish.ID] = time.Now()
			continue
		}

		if time.Since(firstSeen) < 15*time.Second {
			continue
		}

		if !verifyGroups() {
			return
		}

		missing, err := s.familyGift.IsGiftMissing(
			ctx, uid, familyGiftID, state.GiftID,
		)

		if err != nil || !missing {
			s.log.Warn(
				"Family Gift remote absence not confirmed",
				"gift_id", state.GiftID,
				"err", err,
			)
			continue
		}

		photo, err := s.store.DeleteFamilyGiftWish(
			ctx, uid, familyGiftID,
			state.GiftID, wish, snapshot, false,
		)

		if err != nil {
			s.log.Warn(
				"Family Gift inbound deletion blocked",
				"wish_id", wish.ID,
			)
			continue
		}

		s.lookoutDrop(ctx, uid, &wish)
		s.removeFile(photo)

		delete(missingByWish, wish.ID)

		s.log.Info(
			"Family Gift inbound deletion completed",
			"wish_id", wish.ID,
			"gift_id", state.GiftID,
		)
	}
}

func familyGiftDeletableTitle(title string) bool {
	return strings.TrimSpace(title) != ""
}
