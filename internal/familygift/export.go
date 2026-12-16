package familygift

import (
	"context"
	"errors"
	"fmt"
	"net/http"
)

type CreateGiftInput struct {
	Name                   string  `json:"name"`
	Price                  float64 `json:"price"`
	PhotoURL               string  `json:"photoUrl"`
	GiftURL                string  `json:"giftUrl"`
	GiftAffiliatedURL      string  `json:"giftAffiliatedUrl"`
	GiftComment            string  `json:"giftComment"`
	Rate                   *int    `json:"rate"`
	ListOfHouseIDs         []int64 `json:"listOfHouseIds"`
	CanBeTakenMultipleTime bool    `json:"canBeTakenMultipleTime"`
	Category               any     `json:"category"`
}

func (c *Client) CreateGift(
	ctx context.Context,
	token string,
	userID int64,
	in CreateGiftInput,
) (*Gift, error) {
	var gift Gift

	err := c.request(
		ctx,
		http.MethodPost,
		fmt.Sprintf("/addGiftToUser?idUser=%d", userID),
		"token",
		token,
		in,
		&gift,
	)

	if err != nil {
		return nil, err
	}

	if gift.ID <= 0 {
		return nil, errors.New(
			"familygift: missing created gift ID",
		)
	}

	return &gift, nil
}

func (m *SessionManager) ExportGift(
	ctx context.Context,
	userID int64,
	expectedID int64,
	in CreateGiftInput,
) (*Gift, error) {
	token, err := m.AccessToken(ctx, userID)
	if err != nil {
		return nil, err
	}

	claims, err := ParseJWT(token)
	if err != nil {
		return nil, err
	}

	ownID, err := claims.UserID()
	if err != nil {
		return nil, err
	}

	if ownID != expectedID {
		return nil, errors.New(
			"familygift: account changed",
		)
	}

	houses, err := m.client.GetMyHouses(ctx, token)
	if err != nil {
		return nil, err
	}

	allowed := map[int64]bool{}

	for _, house := range houses {
		allowed[house.ID] = true
	}

	if len(in.ListOfHouseIDs) == 0 {
		return nil, errors.New(
			"familygift: no destination group",
		)
	}

	for _, id := range in.ListOfHouseIDs {
		if !allowed[id] {
			return nil, ErrMemberNotAllowed
		}
	}

	return m.client.CreateGift(ctx, token, ownID, in)
}
