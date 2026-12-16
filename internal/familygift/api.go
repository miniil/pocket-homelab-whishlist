package familygift

import (
	"context"
	"fmt"
	"net/http"
)

func (c *Client) GetMyGifts(
	ctx context.Context,
	token string,
) ([]Gift, error) {
	var gifts []Gift

	err := c.request(
		ctx,
		http.MethodGet,
		"/api/v2/me/gifts",
		"token",
		token,
		nil,
		&gifts,
	)

	return gifts, err
}

func (c *Client) GetHouse(
	ctx context.Context,
	token string,
	houseID int64,
) (*House, error) {
	var house House

	err := c.request(
		ctx,
		http.MethodGet,
		fmt.Sprintf("/house/getById?houseId=%d", houseID),
		"token",
		token,
		nil,
		&house,
	)

	if err != nil {
		return nil, err
	}

	return &house, nil
}

func (c *Client) GetGiftInfosFromURL(
	ctx context.Context,
	token string,
	productURL string,
) (*Product, error) {
	var product Product

	payload := map[string]string{
		"url": productURL,
	}

	err := c.request(
		ctx,
		http.MethodPost,
		"/getGiftInfosFromUrl",
		"token",
		token,
		payload,
		&product,
	)

	if err != nil {
		return nil, err
	}

	return &product, nil
}

func (c *Client) GetMyHouses(
	ctx context.Context,
	token string,
) ([]House, error) {
	houses := []House{}

	err := c.request(
		ctx,
		http.MethodGet,
		"/api/v2/me/houses",
		"token",
		token,
		nil,
		&houses,
	)

	return houses, err
}
