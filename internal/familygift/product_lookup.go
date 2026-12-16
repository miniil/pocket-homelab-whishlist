package familygift

import (
	"context"
	"errors"
)

func (m *SessionManager) LookupProduct(
	ctx context.Context,
	userID int64,
	productURL string,
) (*Product, error) {
	account, err := m.store.GetFamilyGiftAccount(
		ctx, userID,
	)

	if err != nil {
		return nil, err
	}

	if !account.ProductLookupEnabled {
		return nil, errors.New(
			"familygift: product lookup disabled",
		)
	}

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

	current, err := m.store.GetFamilyGiftAccount(
		ctx, userID,
	)

	if err != nil {
		return nil, err
	}

	if !current.ProductLookupEnabled ||
		current.FamilyGiftUserID != ownID ||
		current.FamilyGiftUserID != account.FamilyGiftUserID {
		return nil, errors.New(
			"familygift: product lookup not authorized",
		)
	}

	return m.client.GetGiftInfosFromURL(
		ctx, token, productURL,
	)
}
