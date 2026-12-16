package server

import (
	"context"
	"encoding/json"
	"github.com/abjelosevic88/pocket-homelab-wishlist/internal/product"
	"math"
	"strings"
	"time"

	"github.com/abjelosevic88/pocket-homelab-wishlist/internal/familygift"
	"github.com/abjelosevic88/pocket-homelab-wishlist/internal/store"
)

type familyGiftEditState struct {
	Priority int    `json:"priority"`
	URL      string `json:"url"`
	ImageURL string `json:"image_url"`
	Title    string `json:"title"`
	Notes    string `json:"notes"`
	Price    int64  `json:"price"`
}

func (v familyGiftEditState) snapshot() string {
	b, _ := json.Marshal(v)
	return string(b)
}

func localGiftEditState(w store.Wish) familyGiftEditState {
	return familyGiftEditState{
		Title:    w.Title,
		Priority: w.Priority,
		URL:      familyGiftSafeURL(w.URL),
		ImageURL: familyGiftSafeURL(w.ImageURL),
		Notes:    w.Notes,
		Price:    w.Price,
	}
}

func remoteGiftEditState(g familygift.Gift) familyGiftEditState {
	return familyGiftEditState{
		Title:    strings.TrimSpace(g.Name),
		Priority: familygift.PriorityFromRate(g.Rate),
		URL:      familyGiftSafeURL(g.GiftURL),
		ImageURL: familyGiftSafeURL(g.PhotoURL),
		Notes:    g.GiftComment,
		Price:    int64(math.Round(g.Price * 100)),
	}
}

func (s *Server) familyGiftAutoUpdate(
	ctx context.Context,
	target familyGiftSyncView,
) {
	if !target.Options.Update {
		return
	}

	s.familyGiftSyncMu.Lock()
	defer s.familyGiftSyncMu.Unlock()

	listID := target.ListID

	var uid int64

	err := s.store.DB.QueryRowContext(ctx, `
SELECT user_id
FROM lists
WHERE id = ?
  AND kind = 'mine'
  AND archived = 0
`, listID).Scan(&uid)

	if err != nil || uid != target.OwnerID {
		return
	}

	account, err := s.store.GetFamilyGiftAccount(ctx, uid)

	if err != nil ||
		account.FamilyGiftUserID !=
			target.FamilyGiftID {
		return
	}

	links, err := s.store.GetFamilyGiftListLinks(ctx, uid)
	if err != nil {
		return
	}

	allowed := map[int64]bool{}

	for _, link := range links {
		if link.ListID == listID {
			allowed[link.FamilyGiftHouseID] = true
		}
	}

	if len(allowed) == 0 {
		return
	}

	familyGiftID, gifts, err :=
		s.familyGiftCycleGifts(ctx, target)

	if err != nil ||
		familyGiftID != account.FamilyGiftUserID {
		return
	}

	remote := map[int64]familygift.Gift{}

	for _, gift := range gifts {
		if gift.Owner.ID != familyGiftID ||
			len(gift.ListHouseVisible) == 0 ||
			math.IsNaN(gift.Price) ||
			math.IsInf(gift.Price, 0) ||
			gift.Price < 0 ||
			gift.Price > 1e9 ||
			strings.TrimSpace(gift.Name) == "" ||
			len(strings.TrimSpace(gift.Name)) > 300 {
			continue
		}

		eligible := true

		for _, house := range gift.ListHouseVisible {
			if !allowed[house.ID] {
				eligible = false
				break
			}
		}

		if eligible {
			remote[gift.ID] = gift
		}
	}

	wishes, err := s.store.ListWishes(
		ctx,
		uid,
		store.WishFilter{
			ListID: listID,
			Status: store.StatusWanted,
		},
	)

	if err != nil {
		return
	}

	for _, wish := range wishes {
		if ctx.Err() != nil {
			return
		}

		if wish.Currency != "EUR" {
			continue
		}

		link, err :=
			s.store.GetFamilyGiftExportState(
				ctx,
				uid,
				familyGiftID,
				wish.ID,
			)

		if err != nil ||
			!link.Linked ||
			link.Pending ||
			link.GiftID <= 0 {
			continue
		}

		gift, exists := remote[link.GiftID]

		if !exists {
			// Deletions will be handled separately.
			continue
		}

		local := localGiftEditState(wish)
		distant := remoteGiftEditState(gift)

		if local.Priority < 1 ||
			local.Priority > 3 ||
			distant.Priority == 0 {
			continue
		}

		base, err := s.store.GetFamilyGiftSyncBase(
			ctx, wish.ID,
		)

		if err != nil {
			continue
		}

		if (wish.URL != "" && local.URL == "") ||
			(wish.ImageURL != "" && local.ImageURL == "") ||
			(gift.GiftURL != "" && distant.URL == "") ||
			(gift.PhotoURL != "" && distant.ImageURL == "") {
			continue
		}

		localPicture :=
			wish.PhotoPath != "" && wish.ImageURL == ""

		if localPicture &&
			!familyGiftPhotoUploadEnabled() &&
			distant.ImageURL != "" {
			continue
		}

		if base != "" {
			var fields map[string]json.RawMessage

			if json.Unmarshal([]byte(base), &fields) != nil {
				continue
			}

			if _, ok := fields["image_url"]; !ok {
				if local.URL != distant.URL ||
					local.ImageURL != distant.ImageURL {
					s.logFamilyGiftConflict(
						"Family Gift initial URL or image conflict",
						wish.ID,
					)
					continue
				}

				var previous familyGiftEditState

				if json.Unmarshal(
					[]byte(base), &previous,
				) != nil {
					continue
				}

				previous.URL = local.URL
				previous.ImageURL = local.ImageURL
				previous.Priority = local.Priority
				base = previous.snapshot()

				err = s.store.SaveFamilyGiftSyncBase(
					ctx, uid, familyGiftID,
					wish.ID, gift.ID, base,
				)

				if err != nil {
					continue
				}
			}
		}

		// Initialize priority for pre-existing snapshots.
		if base != "" {
			var previous familyGiftEditState

			if json.Unmarshal(
				[]byte(base), &previous,
			) != nil {
				continue
			}

			if previous.Priority == 0 {
				previous.Priority = local.Priority
				base = previous.snapshot()

				err = s.store.SaveFamilyGiftSyncBase(
					ctx, uid, familyGiftID,
					wish.ID, gift.ID, base,
				)

				if err != nil {
					continue
				}
			}
		}

		// New imports can have Pocket's default priority.
		// Initialize from Family Gift if other fields agree.
		if base == "" && local.Priority != distant.Priority {
			reference := distant
			reference.Priority = local.Priority

			if reference == local {
				base = local.snapshot()

				err = s.store.SaveFamilyGiftSyncBase(
					ctx, uid, familyGiftID,
					wish.ID, gift.ID, base,
				)

				if err != nil {
					continue
				}
			}
		}

		// Prepare a local image only when the remote
		// version has not changed since our common base.
		if localPicture && familyGiftPhotoUploadEnabled() {
			if base == "" {
				// New exports may initially have no image.
				if local != distant ||
					distant.ImageURL != "" {
					continue
				}

				base = distant.snapshot()

				err = s.store.SaveFamilyGiftSyncBase(
					ctx, uid, familyGiftID,
					wish.ID, gift.ID, base,
				)

				if err != nil {
					continue
				}
			}

			if distant.snapshot() != base {
				var previous familyGiftEditState
				baseErr := json.Unmarshal([]byte(base), &previous)

				differences := func(a, b familyGiftEditState) []string {
					fields := []string{}

					if a.Title != b.Title {
						fields = append(fields, "title")
					}
					if a.Notes != b.Notes {
						fields = append(fields, "notes")
					}
					if a.Price != b.Price {
						fields = append(fields, "price")
					}
					if a.Priority != b.Priority {
						fields = append(fields, "priority")
					}
					if a.URL != b.URL {
						fields = append(fields, "url")
					}
					if a.ImageURL != b.ImageURL {
						fields = append(fields, "image_url")
					}

					return fields
				}

				s.logFamilyGiftConflict(
					"Family Gift photo conflict",
					wish.ID,
					"base_valid", baseErr == nil,
					"remote_diff", strings.Join(
						differences(previous, distant), ",",
					),
					"local_diff", strings.Join(
						differences(previous, local), ",",
					),
				)
				continue
			}

			prepared, photoErr :=
				s.prepareFamilyGiftPhoto(
					ctx, uid, familyGiftID, &wish,
				)

			if photoErr != nil {
				s.log.Debug(
					"Family Gift local photo not synchronized",
					"wish_id", wish.ID,
					"error", photoErr.Error(),
				)
				continue
			}

			wish = *prepared
			local = localGiftEditState(wish)
		}

		localSnapshot := local.snapshot()
		remoteSnapshot := distant.snapshot()

		// Both sides agree: establish or refresh baseline.
		if localSnapshot == remoteSnapshot {
			s.familyGiftConflictLogs.clear(wish.ID)
			if base != localSnapshot {
				err = s.store.SaveFamilyGiftSyncBase(
					ctx, uid, familyGiftID,
					wish.ID, gift.ID,
					localSnapshot,
				)

				if err == nil {
					s.log.Info(
						"Family Gift baseline synchronized",
						"wish_id", wish.ID,
					)
				}
			}

			continue
		}

		// Existing gifts with no reliable common baseline
		// must not overwrite one another automatically.
		if base == "" {
			s.logFamilyGiftConflict(
				"Family Gift initial conflict",
				wish.ID,
			)
			continue
		}

		localChanged := localSnapshot != base
		remoteChanged := remoteSnapshot != base

		switch {
		case localChanged && remoteChanged:
			s.logFamilyGiftConflict(
				"Family Gift modification conflict",
				wish.ID,
			)

		case localChanged:
			// Check Pocket again before sending its changes.
			current, err := s.store.GetWish(
				ctx, uid, wish.ID,
			)

			if err != nil ||
				current.ListID != listID ||
				current.Status != store.StatusWanted ||
				current.Currency != "EUR" ||
				current.PhotoPath != wish.PhotoPath ||
				localGiftEditState(*current) != local {
				continue
			}

			err = s.familyGift.UpdateOwnGift(
				ctx,
				uid,
				familyGiftID,
				gift,
				local.Title,
				local.Notes,
				float64(local.Price)/100,
				local.Priority,
				local.URL,
				local.ImageURL,
			)

			if err != nil {
				s.log.Warn(
					"Family Gift outbound update failed",
					"wish_id", wish.ID,
				)
				return
			}

			s.log.Info(
				"Family Gift outbound update sent",
				"wish_id", wish.ID,
			)

			// Confirm image updates immediately, so that another
			// local replacement does not use an outdated baseline.
			if local.ImageURL != distant.ImageURL {
				confirmCtx, cancel := context.WithTimeout(
					ctx, 20*time.Second,
				)

				confirmedID, confirmedGifts, confirmErr :=
					s.familyGift.GetOwnGifts(confirmCtx, uid)

				cancel()

				confirmed := false

				if confirmErr == nil &&
					confirmedID == familyGiftID {

					for _, confirmedGift := range confirmedGifts {
						if confirmedGift.ID != gift.ID ||
							confirmedGift.Owner.ID != familyGiftID ||
							len(confirmedGift.ListHouseVisible) == 0 {
							continue
						}

						eligible := true

						for _, house := range confirmedGift.ListHouseVisible {
							if !allowed[house.ID] {
								eligible = false
								break
							}
						}

						if !eligible ||
							remoteGiftEditState(confirmedGift) != local {
							continue
						}

						saveErr := s.store.SaveFamilyGiftSyncBase(
							ctx,
							uid,
							familyGiftID,
							wish.ID,
							gift.ID,
							local.snapshot(),
						)

						if saveErr == nil {
							confirmed = true

							s.log.Info(
								"Family Gift photo baseline confirmed",
								"wish_id", wish.ID,
							)
						}

						break
					}
				}

				if !confirmed {
					s.log.Warn(
						"Family Gift photo update awaiting confirmation",
						"wish_id", wish.ID,
					)
				}
			}

			// Other updates are confirmed during the next cycle.
			return

		case remoteChanged:

			photoPath := wish.PhotoPath
			newPhoto := ""

			if distant.ImageURL != local.ImageURL {
				photoPath = ""

				if distant.ImageURL != "" {
					photoCtx, cancel := context.WithTimeout(
						ctx, 20*time.Second,
					)

					b, ext, photoErr := s.fetch.Image(
						photoCtx,
						distant.ImageURL,
						8<<20,
					)

					cancel()

					if photoErr != nil {
						s.log.Warn(
							"Family Gift picture download failed",
							"wish_id", wish.ID,
						)
						continue
					}

					newPhoto, photoErr = s.saveFile(
						"photos", ext, b,
					)

					if photoErr != nil {
						continue
					}

					photoPath = newPhoto
				}
			}

			storeName := wish.Store

			if distant.URL != local.URL {
				storeName = product.StoreName(distant.URL)
			}

			err = s.store.ApplyFamilyGiftRemoteEdit(
				ctx,
				uid,
				familyGiftID,
				gift.ID,
				wish,
				distant.Title,
				distant.Notes,
				distant.URL,
				storeName,
				distant.ImageURL,
				photoPath,
				distant.Price,
				distant.Priority,
			)

			if err != nil {
				if newPhoto != "" {
					s.removeFile(newPhoto)
				}

				s.log.Warn(
					"Family Gift inbound update failed",
					"wish_id", wish.ID,
				)
				continue
			}

			if photoPath != wish.PhotoPath {
				s.removeFile(wish.PhotoPath)
			}

			if distant.URL != local.URL {
				s.lookoutDrop(ctx, uid, &wish)
			}

			err = s.store.SaveFamilyGiftSyncBase(
				ctx,
				uid,
				familyGiftID,
				wish.ID,
				gift.ID,
				remoteSnapshot,
			)

			if err != nil {
				s.log.Warn(
					"Family Gift baseline save failed",
					"wish_id", wish.ID,
				)
			}

			s.log.Info(
				"Family Gift inbound update completed",
				"wish_id", wish.ID,
			)
		}
	}
}
