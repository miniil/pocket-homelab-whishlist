package server

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/abjelosevic88/pocket-homelab-wishlist/internal/familygift"
	"github.com/abjelosevic88/pocket-homelab-wishlist/internal/store"
)

func (s *Server) handleFamilyGiftExport(
	w http.ResponseWriter,
	r *http.Request,
) {
	w.Header().Set("Cache-Control", "no-store")

	ctx := r.Context()
	uid := actorID(ctx)

	if uid <= 0 || ctx.Value(linkAppKey) != nil {
		writeErr(w, http.StatusForbidden,
			"Personal account required")
		return
	}

	if s.familyGift == nil {
		writeErr(w, http.StatusServiceUnavailable,
			"Family Gift integration is disabled")
		return
	}

	var in struct {
		Confirm bool `json:"confirm"`
	}

	if !familyGiftDecode(w, r, &in) {
		return
	}

	if !in.Confirm {
		writeErr(w, http.StatusBadRequest,
			"Export confirmation required")
		return
	}

	wishID := idParam(r, "id")

	wish, err := s.store.GetWish(ctx, uid, wishID)
	if err != nil {
		writeErr(w, http.StatusNotFound, "Wish not found")
		return
	}

	if wish.Status != store.StatusWanted {
		writeErr(w, http.StatusBadRequest,
			"Only wanted gifts can be exported")
		return
	}

	if wish.Price > 0 && wish.Currency != "EUR" {
		writeErr(w, http.StatusBadRequest,
			"Only EUR prices are currently supported")
		return
	}

	account, err := s.store.GetFamilyGiftAccount(ctx, uid)
	if err != nil {
		writeErr(w, http.StatusNotFound,
			"No Family Gift account associated")
		return
	}

	links, err := s.store.GetFamilyGiftListLinks(ctx, uid)
	if err != nil {
		writeErr(w, http.StatusInternalServerError,
			"Could not retrieve list associations")
		return
	}

	houseIDs := []int64{}

	for _, link := range links {
		if link.ListID == wish.ListID {
			houseIDs = append(
				houseIDs,
				link.FamilyGiftHouseID,
			)
		}
	}

	if len(houseIDs) == 0 {
		writeErr(w, http.StatusBadRequest,
			"Wishlist is not associated with Family Gift")
		return
	}

	gift, err := s.exportFamilyGiftWish(
		ctx, uid, account.FamilyGiftUserID,
		wish, houseIDs,
	)

	switch {
	case errors.Is(err, store.ErrConflict):
		writeErr(w, http.StatusConflict,
			"Gift already exported or export pending")
		return

	case errors.Is(err, errExportUnconfirmed):
		writeErr(w, http.StatusBadGateway,
			"Export not confirmed. Check Family Gift.")
		return

	case errors.Is(err, errExportAssociation):
		writeErr(w, http.StatusInternalServerError,
			"Gift created but association could not be saved")
		return

	case err != nil:
		writeErr(w, http.StatusBadRequest,
			"Could not prepare export")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"exported":           true,
		"wish_id":            wish.ID,
		"familygift_gift_id": gift.ID,
		"house_ids":          houseIDs,
	})
}

func (s *Server) handleFamilyGiftExportStatus(
	w http.ResponseWriter,
	r *http.Request,
) {
	w.Header().Set("Cache-Control", "no-store")

	ctx := r.Context()
	uid := actorID(ctx)

	if uid <= 0 || ctx.Value(linkAppKey) != nil {
		writeErr(w, http.StatusForbidden,
			"Personal account required")
		return
	}

	wishID := idParam(r, "id")

	wish, err := s.store.GetWish(ctx, uid, wishID)
	if err != nil {
		writeErr(w, http.StatusNotFound, "Wish not found")
		return
	}

	result := map[string]any{
		"enabled":            s.familyGift != nil,
		"connected":          false,
		"linked":             false,
		"pending":            false,
		"can_export":         false,
		"familygift_gift_id": 0,
		"house_ids":          []int64{},
	}

	if s.familyGift == nil {
		writeJSON(w, http.StatusOK, result)
		return
	}

	account, err := s.store.GetFamilyGiftAccount(ctx, uid)

	if errors.Is(err, store.ErrNotFound) {
		writeJSON(w, http.StatusOK, result)
		return
	}

	if err != nil {
		writeErr(w, http.StatusInternalServerError,
			"Could not retrieve account")
		return
	}

	state, err := s.store.GetFamilyGiftExportState(
		ctx, uid, account.FamilyGiftUserID, wishID,
	)

	if err != nil {
		writeErr(w, http.StatusInternalServerError,
			"Could not retrieve export status")
		return
	}

	links, err := s.store.GetFamilyGiftListLinks(ctx, uid)

	if err != nil {
		writeErr(w, http.StatusInternalServerError,
			"Could not retrieve group associations")
		return
	}

	houseIDs := []int64{}

	for _, link := range links {
		if link.ListID == wish.ListID {
			houseIDs = append(houseIDs,
				link.FamilyGiftHouseID)
		}
	}

	list, err := s.store.GetList(ctx, uid, wish.ListID)

	if err != nil {
		writeErr(w, http.StatusNotFound, "List not found")
		return
	}

	result["connected"] = true
	result["linked"] = state.Linked
	result["pending"] = state.Pending
	result["familygift_gift_id"] = state.GiftID
	result["house_ids"] = houseIDs

	result["can_export"] =
		!state.Linked &&
			!state.Pending &&
			len(houseIDs) > 0 &&
			wish.Status == store.StatusWanted &&
			list.Kind == store.KindMine &&
			!list.Archived &&
			(wish.Price == 0 || wish.Currency == "EUR")

	writeJSON(w, http.StatusOK, result)
}

var errExportUnconfirmed = errors.New(
	"familygift: export not confirmed",
)

var errExportAssociation = errors.New(
	"familygift: association could not be saved",
)

func (s *Server) exportFamilyGiftWish(
	ctx context.Context,
	uid, familyGiftID int64,
	wish *store.Wish,
	houseIDs []int64,
) (*familygift.Gift, error) {
	if familyGiftPhotoUploadEnabled() &&
		wish.PhotoPath != "" &&
		wish.ImageURL == "" {

		state, err :=
			s.store.GetFamilyGiftExportState(
				ctx, uid, familyGiftID, wish.ID,
			)

		if err != nil {
			return nil, err
		}

		if state.Linked || state.Pending {
			return nil, store.ErrConflict
		}

		ownID, houses, err :=
			s.familyGift.GetOwnHouses(ctx, uid)

		if err != nil || ownID != familyGiftID {
			return nil, errors.New(
				"familygift: account not confirmed",
			)
		}

		allowed := map[int64]bool{}

		for _, house := range houses {
			allowed[house.ID] = true
		}

		if len(houseIDs) == 0 {
			return nil, store.ErrConflict
		}

		for _, id := range houseIDs {
			if !allowed[id] {
				return nil, store.ErrConflict
			}
		}

		prepared, err :=
			s.prepareFamilyGiftPhoto(
				ctx, uid, familyGiftID, wish,
			)

		if err != nil {
			return nil, err
		}

		wish = prepared
	}

	err := s.store.ClaimFamilyGiftExport(
		ctx, uid, familyGiftID,
		wish.ID, wish.ListID,
	)

	if err != nil {
		return nil, err
	}

	gift, err := s.familyGift.ExportGift(
		ctx,
		uid,
		familyGiftID,
		familygift.CreateGiftInput{
			Name:           wish.Title,
			Rate:           familygift.RateForPriority(wish.Priority),
			Price:          float64(wish.Price) / 100,
			PhotoURL:       familyGiftSafeURL(wish.ImageURL),
			GiftURL:        familyGiftSafeURL(wish.URL),
			GiftComment:    wish.Notes,
			ListOfHouseIDs: houseIDs,
		},
	)

	if err != nil {
		return nil, errExportUnconfirmed
	}

	saveCtx, cancel := context.WithTimeout(
		context.WithoutCancel(ctx),
		5*time.Second,
	)
	defer cancel()

	err = s.store.FinishFamilyGiftExport(
		saveCtx,
		uid,
		familyGiftID,
		wish.ID,
		gift.ID,
	)

	if err != nil {
		return nil, errExportAssociation
	}

	return gift, nil
}
