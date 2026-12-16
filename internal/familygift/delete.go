package familygift

import (
	"context"
	"errors"
	"fmt"
	"net/http"
)

func (m *SessionManager) deletionToken(
	ctx context.Context,
	userID, expectedID int64,
) (string, error) {
	token, err := m.AccessToken(ctx, userID)
	if err != nil {
		return "", err
	}

	claims, err := ParseJWT(token)
	if err != nil {
		return "", err
	}

	ownID, err := claims.UserID()
	if err != nil || ownID != expectedID {
		return "", errors.New("familygift: account changed")
	}

	return token, nil
}

func (m *SessionManager) DeleteOwnGift(
	ctx context.Context,
	userID, expectedID int64,
	previous Gift,
) error {
	token, err := m.deletionToken(ctx, userID, expectedID)
	if err != nil {
		return err
	}

	gifts, err := m.client.GetMyGifts(ctx, token)
	if err != nil {
		return err
	}

	for _, gift := range gifts {
		if gift.ID != previous.ID {
			continue
		}

		if gift.Owner.ID != expectedID {
			return ErrMemberNotAllowed
		}

		if gift.Name != previous.Name ||
			gift.Price != previous.Price ||
			gift.GiftComment != previous.GiftComment ||
			gift.PhotoURL != previous.PhotoURL ||
			gift.GiftURL != previous.GiftURL ||
			!sameGiftHouses(
				gift.ListHouseVisible,
				previous.ListHouseVisible,
			) {
			return errors.New("familygift: deletion conflict")
		}

		return m.client.request(
			ctx,
			http.MethodPost,
			fmt.Sprintf("/deleteGift?idGift=%d", gift.ID),
			"token",
			token,
			nil,
			nil,
		)
	}

	return errors.New("familygift: gift no longer in own list")
}

func (m *SessionManager) IsGiftMissing(
	ctx context.Context,
	userID, expectedID, giftID int64,
) (bool, error) {
	token, err := m.deletionToken(ctx, userID, expectedID)
	if err != nil {
		return false, err
	}

	var gift Gift

	err = m.client.request(
		ctx,
		http.MethodGet,
		fmt.Sprintf("/getGiftById?idGift=%d", giftID),
		"token",
		token,
		nil,
		&gift,
	)

	if err != nil &&
		err.Error() == "familygift: HTTP 404" {
		return true, nil
	}

	return false, err
}
