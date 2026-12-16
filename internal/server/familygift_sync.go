package server

import (
	"context"
	"errors"
	"time"

	"github.com/abjelosevic88/pocket-homelab-wishlist/internal/store"
)

func (s *Server) familyGiftAutoExportLoop(
	ctx context.Context,
) {
	if s.familyGift == nil {
		return
	}

	s.log.Info(
		"Family Gift multi-list synchronization worker started",
	)

	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	lastRun := map[familyGiftScopeKey]time.Time{}

	for {
		if ctx.Err() != nil {
			return
		}

		requested := map[int64]bool{}

		s.familyGiftWakeLists.Range(
			func(key, value any) bool {
				if id, ok := key.(int64); ok {
					if _, exists :=
						s.familyGiftWakeLists.LoadAndDelete(key); exists {
						requested[id] = true
					}
				}
				return true
			},
		)

		targets, err :=
			s.readFamilyGiftSyncTargets(ctx, 0)

		if err != nil {
			s.log.Warn(
				"Could not read Family Gift synchronization targets",
			)
		} else {
			active := map[familyGiftScopeKey]bool{}

			for _, target := range targets {
				if ctx.Err() != nil {
					return
				}

				key := target.key()

				if !target.Options.valid() ||
					!target.Options.enabled() {
					delete(s.familyGiftMissing, key)
					continue
				}

				active[key] = true

				if !target.Options.Delete {
					delete(s.familyGiftMissing, key)
				}

				interval := time.Duration(
					target.Options.Interval,
				) * time.Second

				if !requested[0] &&
					!requested[target.ListID] &&
					time.Since(lastRun[key]) < interval {
					continue
				}

				workers := []func(
					context.Context,
					familyGiftSyncView,
				){
					s.familyGiftAutoExport,
					s.familyGiftAutoImport,
					s.familyGiftAutoUpdate,
					s.familyGiftAutoDelete,
				}

				cycleCtx := newFamilyGiftCycle(ctx, target)

				for _, worker := range workers {
					if ctx.Err() != nil {
						return
					}

					current, err :=
						s.readFamilyGiftSyncTarget(
							ctx,
							target.OwnerID,
							target.ListID,
						)

					if err != nil ||
						!current.Available ||
						current.key() != key ||
						!current.Options.valid() {
						break
					}

					worker(cycleCtx, current)
				}

				lastRun[key] = time.Now()
			}

			for key := range lastRun {
				if !active[key] {
					delete(lastRun, key)
				}
			}

			for key := range s.familyGiftMissing {
				if !active[key] {
					delete(s.familyGiftMissing, key)
				}
			}
		}

		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		case <-s.familyGiftWake:
		}
	}
}

func (s *Server) familyGiftAutoExport(
	ctx context.Context,
	target familyGiftSyncView,
) {
	if !target.Options.Export {
		return
	}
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

	account, err :=
		s.store.GetFamilyGiftAccount(ctx, uid)

	if err != nil ||
		account.FamilyGiftUserID !=
			target.FamilyGiftID {
		return
	}

	links, err :=
		s.store.GetFamilyGiftListLinks(ctx, uid)

	if err != nil {
		return
	}

	houseIDs := []int64{}

	for _, link := range links {
		if link.ListID == listID {
			houseIDs = append(
				houseIDs,
				link.FamilyGiftHouseID,
			)
		}
	}

	if len(houseIDs) == 0 {
		return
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

		if wish.ID <= target.AfterID ||
			wish.Source != "" ||
			wish.Quantity != 1 ||
			(wish.Price > 0 && wish.Currency != "EUR") {
			continue
		}

		state, err :=
			s.store.GetFamilyGiftExportState(
				ctx,
				uid,
				account.FamilyGiftUserID,
				wish.ID,
			)

		if err != nil ||
			state.Linked ||
			state.Pending {
			continue
		}

		gift, err := s.exportFamilyGiftWish(
			ctx,
			uid,
			account.FamilyGiftUserID,
			&wish,
			houseIDs,
		)

		if errors.Is(err, store.ErrConflict) {
			continue
		}

		if err != nil {
			s.log.Warn(
				"Family Gift automatic export failed",
				"wish_id", wish.ID,
				"err", err,
			)
			return
		}

		s.log.Info(
			"Family Gift automatic export completed",
			"wish_id", wish.ID,
			"familygift_gift_id", gift.ID,
		)

		// Maximum one export per cycle.
		return
	}
}

func (s *Server) wakeFamilyGift(listIDs ...int64) {
	if len(listIDs) == 0 {
		s.familyGiftWakeLists.Store(int64(0), true)
	} else {
		for _, id := range listIDs {
			s.familyGiftWakeLists.Store(id, true)
		}
	}

	select {
	case s.familyGiftWake <- struct{}{}:
	default:
	}
}
