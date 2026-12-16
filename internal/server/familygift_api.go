package server

import (
	"encoding/json"
	"errors"
	"mime"
	"net/http"
	"strings"

	"github.com/abjelosevic88/pocket-homelab-wishlist/internal/familygift"
	"github.com/abjelosevic88/pocket-homelab-wishlist/internal/store"
)

func (s *Server) handleFamilyGiftStatus(
	w http.ResponseWriter,
	r *http.Request,
) {
	w.Header().Set("Cache-Control", "no-store")

	if actorID(r.Context()) <= 0 ||
		r.Context().Value(linkAppKey) != nil {
		writeErr(
			w,
			http.StatusForbidden,
			"Personal account required",
		)
		return
	}

	result := map[string]any{
		"enabled":   s.familyGift != nil,
		"connected": false,
	}

	if s.familyGift == nil {
		writeJSON(w, http.StatusOK, result)
		return
	}

	account, err := s.store.GetFamilyGiftAccount(
		r.Context(),
		actorID(r.Context()),
	)

	if errors.Is(err, store.ErrNotFound) {
		writeJSON(w, http.StatusOK, result)
		return
	}

	if err != nil {
		writeErr(w, http.StatusInternalServerError,
			"Could not read Family Gift account")
		return
	}

	result["connected"] = true
	result["account"] = account

	writeJSON(w, http.StatusOK, result)
}

func familyGiftDecode(
	w http.ResponseWriter,
	r *http.Request,
	v any,
) bool {
	mediaType, _, err := mime.ParseMediaType(
		r.Header.Get("Content-Type"),
	)

	if err != nil || mediaType != "application/json" {
		writeErr(w, http.StatusUnsupportedMediaType,
			"Expected application/json")
		return false
	}

	r.Body = http.MaxBytesReader(w, r.Body, 16<<10)

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(v); err != nil {
		writeErr(w, http.StatusBadRequest,
			"Invalid request")
		return false
	}

	return true
}

func (s *Server) handleFamilyGiftConnect(
	w http.ResponseWriter,
	r *http.Request,
) {
	w.Header().Set("Cache-Control", "no-store")

	if actorID(r.Context()) <= 0 ||
		r.Context().Value(linkAppKey) != nil {
		writeErr(
			w,
			http.StatusForbidden,
			"Personal account required",
		)
		return
	}

	if s.familyGift == nil {
		writeErr(w, http.StatusServiceUnavailable,
			"Family Gift integration is disabled")
		return
	}

	var in struct {
		RefreshToken string `json:"refresh_token"`
	}

	if !familyGiftDecode(w, r, &in) {
		return
	}

	if strings.TrimSpace(in.RefreshToken) == "" {
		writeErr(w, http.StatusBadRequest,
			"Refresh token is required")
		return
	}

	account, err := s.familyGift.Connect(
		r.Context(),
		actorID(r.Context()),
		in.RefreshToken,
	)

	if errors.Is(err, store.ErrConflict) {
		writeErr(w, http.StatusConflict,
			"This Family Gift account is already associated")
		return
	}

	if err != nil {
		writeErr(w, http.StatusBadRequest,
			"Could not connect Family Gift account")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"enabled":   true,
		"connected": true,
		"account":   account,
	})
}

func (s *Server) handleFamilyGiftDisconnect(
	w http.ResponseWriter,
	r *http.Request,
) {
	w.Header().Set("Cache-Control", "no-store")

	if actorID(r.Context()) <= 0 ||
		r.Context().Value(linkAppKey) != nil {
		writeErr(
			w,
			http.StatusForbidden,
			"Personal account required",
		)
		return
	}

	uid := actorID(r.Context())

	var err error

	if s.familyGift != nil {
		err = s.familyGift.Disconnect(r.Context(), uid)
	} else {
		err = s.store.DeleteFamilyGiftAccount(r.Context(), uid)
	}

	if err != nil {
		writeErr(w, http.StatusInternalServerError,
			"Could not disconnect Family Gift account")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"enabled":   s.familyGift != nil,
		"connected": false,
	})
}

func (s *Server) handleFamilyGiftSettings(
	w http.ResponseWriter,
	r *http.Request,
) {
	w.Header().Set("Cache-Control", "no-store")

	if actorID(r.Context()) <= 0 ||
		r.Context().Value(linkAppKey) != nil {
		writeErr(
			w,
			http.StatusForbidden,
			"Personal account required",
		)
		return
	}

	if s.familyGift == nil {
		writeErr(w, http.StatusServiceUnavailable,
			"Family Gift integration is disabled")
		return
	}

	var in struct {
		ProductLookupEnabled *bool `json:"product_lookup_enabled"`
	}

	if !familyGiftDecode(w, r, &in) {
		return
	}

	if in.ProductLookupEnabled == nil {
		writeErr(w, http.StatusBadRequest,
			"Missing product_lookup_enabled")
		return
	}

	err := s.familyGift.SetProductLookup(
		r.Context(),
		actorID(r.Context()),
		*in.ProductLookupEnabled,
	)

	if errors.Is(err, store.ErrNotFound) {
		writeErr(w, http.StatusNotFound,
			"No Family Gift account associated")
		return
	}

	if err != nil {
		writeErr(w, http.StatusInternalServerError,
			"Could not save Family Gift settings")
		return
	}

	s.handleFamilyGiftStatus(w, r)
}

func (s *Server) handleFamilyGiftHouses(
	w http.ResponseWriter,
	r *http.Request,
) {
	w.Header().Set("Cache-Control", "no-store")

	if actorID(r.Context()) <= 0 ||
		r.Context().Value(linkAppKey) != nil {
		writeErr(w, http.StatusForbidden,
			"Personal account required")
		return
	}

	if s.familyGift == nil {
		writeErr(w, http.StatusServiceUnavailable,
			"Family Gift integration is disabled")
		return
	}

	houses, err := s.familyGift.GetMyHouses(
		r.Context(),
		actorID(r.Context()),
	)

	if errors.Is(err, store.ErrNotFound) {
		writeErr(w, http.StatusNotFound,
			"No Family Gift account associated")
		return
	}

	if err != nil {
		writeErr(w, http.StatusBadGateway,
			"Could not retrieve Family Gift groups")
		return
	}

	type member struct {
		ID       int64  `json:"id"`
		Username string `json:"username"`
	}

	type house struct {
		ID    int64    `json:"id"`
		Name  string   `json:"name"`
		Users []member `json:"users"`
	}

	result := make([]house, 0, len(houses))

	for _, h := range houses {
		item := house{
			ID:    h.ID,
			Name:  h.Name,
			Users: make([]member, 0, len(h.Users)),
		}

		for _, u := range h.Users {
			item.Users = append(item.Users, member{
				ID:       u.ID,
				Username: u.Username,
			})
		}

		result = append(result, item)
	}

	writeJSON(w, http.StatusOK, result)
}

func (s *Server) handleFamilyGiftGifts(
	w http.ResponseWriter,
	r *http.Request,
) {
	w.Header().Set("Cache-Control", "no-store")

	if actorID(r.Context()) <= 0 ||
		r.Context().Value(linkAppKey) != nil {
		writeErr(w, http.StatusForbidden,
			"Personal account required")
		return
	}

	if s.familyGift == nil {
		writeErr(w, http.StatusServiceUnavailable,
			"Family Gift integration is disabled")
		return
	}

	targetID := idParam(r, "id")

	if targetID <= 0 {
		writeErr(w, http.StatusBadRequest,
			"Invalid Family Gift user ID")
		return
	}

	gifts, err := s.familyGift.GetGiftsForUser(
		r.Context(),
		actorID(r.Context()),
		targetID,
	)

	switch {
	case errors.Is(err, store.ErrNotFound):
		writeErr(w, http.StatusNotFound,
			"No Family Gift account associated")
		return

	case errors.Is(err, familygift.ErrMemberNotAllowed):
		writeErr(w, http.StatusForbidden,
			"User is not a member of your groups")
		return

	case err != nil:
		writeErr(w, http.StatusBadGateway,
			"Could not retrieve Family Gift gifts")
		return
	}

	writeJSON(w, http.StatusOK, gifts)
}
