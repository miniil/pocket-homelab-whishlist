package familygift

import (
	"context"
	"errors"
	"fmt"
	"net/http"
)

func sameGiftHouses(a, b []House) bool {
	if len(a) != len(b) {
		return false
	}

	ids := map[int64]bool{}

	for _, house := range a {
		ids[house.ID] = true
	}

	for _, house := range b {
		if !ids[house.ID] {
			return false
		}
	}

	return true
}

func (m *SessionManager) UpdateOwnGift(
	ctx context.Context,
	userID, expectedID int64,
	previous Gift,
	name, comment string,
	price float64,
	priority int,
	productURL, photoURL string,
) error {
	token, err := m.AccessToken(ctx, userID)
	if err != nil {
		return err
	}

	claims, err := ParseJWT(token)
	if err != nil {
		return err
	}

	ownID, err := claims.UserID()
	if err != nil {
		return err
	}

	if ownID != expectedID {
		return errors.New("familygift: account changed")
	}

	// Read again before writing to detect concurrent edits.
	gifts, err := m.client.GetMyGifts(ctx, token)
	if err != nil {
		return err
	}

	for _, gift := range gifts {
		if gift.ID != previous.ID {
			continue
		}

		if gift.Owner.ID != ownID {
			return ErrMemberNotAllowed
		}

		if gift.Name != previous.Name ||
			gift.Price != previous.Price ||
			gift.GiftComment != previous.GiftComment ||
			PriorityFromRate(gift.Rate) !=
				PriorityFromRate(previous.Rate) ||
			gift.GiftURL != previous.GiftURL ||
			gift.PhotoURL != previous.PhotoURL ||
			!sameGiftHouses(
				gift.ListHouseVisible,
				previous.ListHouseVisible,
			) {
			return errors.New(
				"familygift: remote gift changed",
			)
		}

		houseIDs := []int64{}

		for _, house := range gift.ListHouseVisible {
			houseIDs = append(houseIDs, house.ID)
		}

		rate := gift.Rate

		// Preserve the exact Family Gift rating unless
		// Pocket changed its priority.
		if PriorityFromRate(rate) != priority {
			rate = RateForPriority(priority)

			if rate == nil {
				return errors.New(
					"familygift: invalid priority",
				)
			}
		}

		payload := map[string]any{
			"name":                   name,
			"price":                  price,
			"photoUrl":               photoURL,
			"giftUrl":                productURL,
			"giftComment":            comment,
			"rate":                   rate,
			"listHouseId":            houseIDs,
			"canBeTakenMultipleTime": gift.CanBeTakenMultipleTime,
			"category":               gift.Category,
		}

		return m.client.request(
			ctx,
			http.MethodPut,
			fmt.Sprintf(
				"/updateGift?idGift=%d",
				gift.ID,
			),
			"token",
			token,
			payload,
			nil,
		)
	}

	return errors.New("familygift: gift not found")
}
