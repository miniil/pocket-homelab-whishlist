package familygift

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

const BaseURL = "https://api2.family-gift.fr/family_gift"

type Client struct {
	httpClient *http.Client
	baseURL    string
}

type Tokens struct {
	Token        string `json:"token"`
	RefreshToken string `json:"refreshToken"`
}

func NewClient() *Client {
	return &Client{
		baseURL: BaseURL,
		httpClient: &http.Client{
			Timeout: 15 * time.Second,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

func (c *Client) request(
	ctx context.Context,
	method string,
	endpoint string,
	headerName string,
	token string,
	payload any,
	result any,
) error {
	var body bytes.Buffer

	if payload != nil {
		if err := json.NewEncoder(&body).Encode(payload); err != nil {
			return err
		}
	}

	req, err := http.NewRequestWithContext(
		ctx,
		method,
		c.baseURL+endpoint,
		&body,
	)
	if err != nil {
		return err
	}

	req.Header.Set("Accept", "application/json")

	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	if token != "" {
		req.Header.Set(headerName, token)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf(
			"familygift: HTTP %d",
			resp.StatusCode,
		)
	}

	if result != nil {
		return json.NewDecoder(resp.Body).Decode(result)
	}

	return nil
}

func (c *Client) RefreshTokens(
	ctx context.Context,
	refreshToken string,
) (*Tokens, error) {
	var tokens Tokens

	err := c.request(
		ctx,
		http.MethodPost,
		"/auth/refreshAuthToken",
		"refreshToken",
		refreshToken,
		nil,
		&tokens,
	)
	if err != nil {
		return nil, err
	}

	if tokens.Token == "" || tokens.RefreshToken == "" {
		return nil, fmt.Errorf("familygift: incomplete token response")
	}

	return &tokens, nil
}
