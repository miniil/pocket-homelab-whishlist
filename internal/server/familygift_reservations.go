package server

import (
	"errors"
	"net/http"

	"github.com/abjelosevic88/pocket-homelab-wishlist/internal/familygift"
	"github.com/abjelosevic88/pocket-homelab-wishlist/internal/store"
)

func (s *Server) handleFamilyGiftReservations(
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
			"Family Gift is not enabled")
		return
	}

	targetID := idParam(r, "owner")

	if targetID <= 0 {
		writeErr(w, http.StatusBadRequest,
			"Invalid member")
		return
	}

	var result any
	var err error

	if r.Method == http.MethodGet {
		result, err = s.familyGift.ReservationGifts(
			ctx, uid, targetID,
		)
	} else {
		var in struct {
			GiftID        int64  `json:"gift_id"`
			Action        string `json:"action"`
			ExpectedPrice int64  `json:"expected_price"`
		}

		if decode(r, &in) != nil ||
			in.GiftID <= 0 ||
			(in.Action != "reserve" &&
				in.Action != "cancel") {
			writeErr(w, http.StatusBadRequest,
				"Invalid reservation request")
			return
		}

		s.familyGiftSyncMu.Lock()
		defer s.familyGiftSyncMu.Unlock()

		result, err = s.familyGift.ChangeReservation(
			ctx,
			uid,
			targetID,
			in.GiftID,
			in.Action,
			in.ExpectedPrice,
		)
	}

	switch {
	case errors.Is(err, familygift.ErrMemberNotAllowed):
		writeErr(w, http.StatusForbidden,
			"Gift not accessible")

	case errors.Is(err, store.ErrNotFound):
		writeErr(w, http.StatusNotFound,
			"Family Gift account not connected")

	case errors.Is(err, familygift.ErrReservationConflict):
		writeErr(w, http.StatusConflict,
			"Reservation status changed. Refresh before retrying.")

	case err != nil:
		writeErr(w, http.StatusBadGateway,
			"Operation not confirmed. Refresh before retrying.")

	default:
		writeJSON(w, http.StatusOK, result)
	}
}
