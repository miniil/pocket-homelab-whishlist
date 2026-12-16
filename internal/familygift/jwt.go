package familygift

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"
)

type JWTClaims struct {
	Subject   string `json:"sub"`
	IssuedAt  int64  `json:"iat"`
	ExpiresAt int64  `json:"exp"`
	JWTID     string `json:"jti"`
}

// ParseJWT reads claims without verifying the signature.
// Authentication must always be confirmed by Family Gift.
func ParseJWT(token string) (*JWTClaims, error) {
	parts := strings.Split(token, ".")

	if len(parts) != 3 {
		return nil, errors.New("familygift: invalid JWT format")
	}

	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, errors.New("familygift: invalid JWT payload")
	}

	var claims JWTClaims

	if err := json.Unmarshal(payload, &claims); err != nil {
		return nil, errors.New("familygift: invalid JWT claims")
	}

	if claims.Subject == "" || claims.ExpiresAt <= 0 {
		return nil, errors.New("familygift: incomplete JWT claims")
	}

	return &claims, nil
}

func (c *JWTClaims) UserID() (int64, error) {
	id, err := strconv.ParseInt(c.Subject, 10, 64)

	if err != nil || id <= 0 {
		return 0, errors.New("familygift: invalid user ID")
	}

	return id, nil
}

func (c *JWTClaims) Expiration() time.Time {
	return time.Unix(c.ExpiresAt, 0).UTC()
}

func (c *JWTClaims) Issued() time.Time {
	return time.Unix(c.IssuedAt, 0).UTC()
}

func (c *JWTClaims) IsExpired() bool {
	return !time.Now().Before(c.Expiration())
}

func (c *JWTClaims) NeedsRefresh(margin time.Duration) bool {
	return !time.Now().Add(margin).Before(c.Expiration())
}
