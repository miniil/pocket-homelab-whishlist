package familygift

import (
	"context"
	"errors"
	"fmt"
	"net/http"
)

var ErrMemberNotAllowed = errors.New(
	"familygift: member not allowed",
)

func (c *Client) GetUserGifts(
	ctx context.Context,
	token string,
	familyGiftUserID int64,
) ([]Gift, error) {
	gifts := []Gift{}

	err := c.request(
		ctx,
		http.MethodGet,
		fmt.Sprintf("/api/v2/users/%d/gifts", familyGiftUserID),
		"token",
		token,
		nil,
		&gifts,
	)

	return gifts, err
}

func (m *SessionManager) GetGiftsForUser(
	ctx context.Context,
	userID int64,
	targetUserID int64,
) ([]Gift, error) {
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

	// Always use the personal endpoint for our own gifts.
	if targetUserID == ownID {
		return m.client.GetMyGifts(ctx, token)
	}

	// Only allow members of the connected user's groups.
	houses, err := m.client.GetMyHouses(ctx, token)
	if err != nil {
		return nil, err
	}

	for _, house := range houses {
		for _, member := range house.Users {
			if member.ID == targetUserID {
				return m.client.GetUserGifts(
					ctx,
					token,
					targetUserID,
				)
			}
		}
	}

	return nil, ErrMemberNotAllowed
}

func (m *SessionManager) GetOwnGifts(
	ctx context.Context,
	userID int64,
) (int64, []Gift, error) {
	token, err := m.AccessToken(ctx, userID)
	if err != nil {
		return 0, nil, err
	}

	claims, err := ParseJWT(token)
	if err != nil {
		return 0, nil, err
	}

	ownID, err := claims.UserID()
	if err != nil {
		return 0, nil, err
	}

	gifts, err := m.client.GetMyGifts(ctx, token)

	return ownID, gifts, err
}
