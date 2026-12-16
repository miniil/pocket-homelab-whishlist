package server

import (
	"context"
	"errors"
	"github.com/abjelosevic88/pocket-homelab-wishlist/internal/familygift"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/abjelosevic88/pocket-homelab-wishlist/internal/currency"
	"github.com/abjelosevic88/pocket-homelab-wishlist/internal/product"
	"github.com/abjelosevic88/pocket-homelab-wishlist/internal/store"
)

func familyGiftSafeURL(value string) string {
	u, err := product.CheckURL(value)

	if err != nil || u.User != nil {
		return ""
	}

	return u.String()
}

func (s *Server) handleFamilyGiftImport(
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
		ListID   int64  `json:"list_id"`
		Currency string `json:"currency"`
	}

	if !familyGiftDecode(w, r, &in) {
		return
	}

	in.Currency = strings.ToUpper(
		strings.TrimSpace(in.Currency),
	)

	if in.ListID <= 0 ||
		in.Currency == "" ||
		!currency.Valid(in.Currency) {
		writeErr(w, http.StatusBadRequest,
			"Valid list and currency required")
		return
	}

	list, err := s.store.GetList(ctx, uid, in.ListID)

	if err != nil ||
		list.Kind != store.KindMine ||
		list.Archived {
		writeErr(w, http.StatusNotFound,
			"Personal wishlist not found")
		return
	}

	familyGiftID, gifts, err :=
		s.familyGift.GetOwnGifts(ctx, uid)

	if err != nil {
		writeErr(w, http.StatusBadGateway,
			"Could not retrieve Family Gift wishes")
		return
	}

	items, invalid := familyGiftImportItems(gifts, in.Currency)

	result, err := s.store.ImportFamilyGiftWishes(
		ctx, uid, familyGiftID, in.ListID, items,
	)

	switch {
	case errors.Is(err, store.ErrNotFound):
		writeErr(w, http.StatusNotFound,
			"Wishlist or association not found")
		return

	case errors.Is(err, store.ErrConflict):
		writeErr(w, http.StatusConflict,
			"Family Gift association changed")
		return

	case err != nil:
		writeErr(w, http.StatusInternalServerError,
			"Could not import Family Gift wishes")
		return
	}

	// Download missing pictures, including previously imported wishes.
	photoCtx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

	wishes, err := s.store.ListWishes(
		photoCtx,
		uid,
		store.WishFilter{
			ListID: in.ListID,
			Status: "all",
		},
	)

	if err == nil {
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

	result.Invalid = invalid

	writeJSON(w, http.StatusOK, result)
}

func familyGiftImportItems(
	gifts []familygift.Gift,
	cur string,
) ([]store.FamilyGiftImportItem, int) {
	items := []store.FamilyGiftImportItem{}
	invalid := 0

	for _, gift := range gifts {
		title := strings.TrimSpace(gift.Name)

		if gift.ID <= 0 ||
			title == "" ||
			len(title) > 300 ||
			math.IsNaN(gift.Price) ||
			math.IsInf(gift.Price, 0) ||
			gift.Price < 0 ||
			gift.Price > 1e9 {
			invalid++
			continue
		}

		price := int64(math.Round(
			gift.Price *
				math.Pow10(currency.Decimals(cur)),
		))

		url := familyGiftSafeURL(gift.GiftURL)

		items = append(items, store.FamilyGiftImportItem{
			GiftID: gift.ID,
			Wish: store.Wish{
				Title:    title,
				URL:      url,
				Store:    product.StoreName(url),
				Notes:    gift.GiftComment,
				ImageURL: familyGiftSafeURL(gift.PhotoURL),
				Price:    price,
				Currency: cur,
			},
		})
	}

	return items, invalid
}
