package server

import (
	"errors"
	"net/http"

	"github.com/abjelosevic88/pocket-homelab-wishlist/internal/store"
)

func (s *Server) handleFamilyGiftListLinks(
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

	links, err := s.store.GetFamilyGiftListLinks(ctx, uid)

	if err != nil {
		writeErr(w, http.StatusInternalServerError,
			"Could not retrieve Family Gift list links")
		return
	}

	writeJSON(w, http.StatusOK, links)
}

func (s *Server) handleFamilyGiftSaveListLinks(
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

	listID := idParam(r, "id")

	var in struct {
		HouseIDs []int64 `json:"house_ids"`
	}

	if !familyGiftDecode(w, r, &in) {
		return
	}

	if listID <= 0 || in.HouseIDs == nil {
		writeErr(w, http.StatusBadRequest,
			"Valid list and house_ids required")
		return
	}

	account, err := s.store.GetFamilyGiftAccount(ctx, uid)

	if err != nil {
		writeErr(w, http.StatusNotFound,
			"No Family Gift account associated")
		return
	}

	familyGiftID := account.FamilyGiftUserID

	if len(in.HouseIDs) > 0 {
		ownID, houses, err :=
			s.familyGift.GetOwnHouses(ctx, uid)

		if err != nil {
			writeErr(w, http.StatusBadGateway,
				"Could not retrieve Family Gift groups")
			return
		}

		familyGiftID = ownID

		allowed := map[int64]bool{}

		for _, house := range houses {
			allowed[house.ID] = true
		}

		seen := map[int64]bool{}

		for _, houseID := range in.HouseIDs {
			if houseID <= 0 || !allowed[houseID] {
				writeErr(w, http.StatusForbidden,
					"Family Gift group not available")
				return
			}

			if seen[houseID] {
				writeErr(w, http.StatusBadRequest,
					"Duplicate Family Gift group")
				return
			}

			seen[houseID] = true
		}
	}

	err = s.store.SaveFamilyGiftListLinks(
		ctx,
		uid,
		familyGiftID,
		listID,
		in.HouseIDs,
	)

	switch {
	case errors.Is(err, store.ErrNotFound):
		writeErr(w, http.StatusNotFound,
			"Personal wishlist not found")
		return

	case errors.Is(err, store.ErrConflict):
		writeErr(w, http.StatusConflict,
			"Group already linked or account changed")
		return

	case err != nil:
		writeErr(w, http.StatusInternalServerError,
			"Could not save list associations")
		return
	}

	s.handleFamilyGiftListLinks(w, r)
}
