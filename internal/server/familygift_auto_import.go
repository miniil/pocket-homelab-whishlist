package server

import (
	"context"
	"errors"
	"time"

	"github.com/abjelosevic88/pocket-homelab-wishlist/internal/familygift"
	"github.com/abjelosevic88/pocket-homelab-wishlist/internal/store"
)

func (s *Server) familyGiftAutoImport(
	ctx context.Context,
	target familyGiftSyncView,
) {
	if !target.Options.Import {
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

	if err != nil {
		s.log.Warn("Family Gift automatic import failed")
		return
	}

	if familyGiftID != account.FamilyGiftUserID {
		return
	}

	filtered := []familygift.Gift{}

	for _, gift := range gifts {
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

		if eligible {
			filtered = append(filtered, gift)
		}
	}

	if len(filtered) == 0 {
		return
	}

	items, invalid := familyGiftImportItems(
		filtered, "EUR",
	)

	result, err := s.store.ImportFamilyGiftWishes(
		ctx,
		uid,
		familyGiftID,
		listID,
		items,
	)

	if errors.Is(err, store.ErrConflict) {
		return
	}

	if err != nil {
		s.log.Warn("Family Gift automatic import failed")
		return
	}

	if result.Imported == 0 {
		return
	}

	s.log.Info(
		"Family Gift automatic import completed",
		"imported", result.Imported,
		"skipped", result.Skipped,
		"invalid", invalid,
	)

	photoCtx, cancel := context.WithTimeout(
		ctx, 60*time.Second,
	)
	defer cancel()

	wishes, err := s.store.ListWishes(
		photoCtx,
		uid,
		store.WishFilter{
			ListID: listID,
			Status: "all",
		},
	)

	if err != nil {
		return
	}

	for _, wish := range wishes {
		if photoCtx.Err() != nil {
			break
		}

		if wish.Source == "familygift" &&
			wish.ImageURL != "" &&
			wish.PhotoPath == "" {
			s.fetchPhoto(
				photoCtx,
				uid,
				wish.ID,
				wish.ImageURL,
			)
		}
	}
}
