package familygift

import (
	"encoding/base64"
	"fmt"
	"testing"
	"time"
)

func fakeJWT(payload string) string {
	header := base64.RawURLEncoding.EncodeToString(
		[]byte(`{"alg":"HS512"}`),
	)

	body := base64.RawURLEncoding.EncodeToString(
		[]byte(payload),
	)

	return header + "." + body + ".fake-signature"
}

func TestParseJWT(t *testing.T) {
	now := time.Now().Unix()

	token := fakeJWT(fmt.Sprintf(
		`{"sub":"12345","iat":%d,"exp":%d,"jti":"test-id"}`,
		now, now+86400,
	))

	claims, err := ParseJWT(token)
	if err != nil {
		t.Fatal(err)
	}

	id, err := claims.UserID()
	if err != nil || id != 12345 {
		t.Fatal("Unexpected user ID")
	}

	if claims.IsExpired() {
		t.Fatal("Token should not be expired")
	}

	if claims.Expiration().Unix() != now+86400 {
		t.Fatal("Unexpected expiration date")
	}

	if claims.JWTID != "test-id" {
		t.Fatal("Unexpected JWT ID")
	}
}

func TestExpiredJWT(t *testing.T) {
	token := fakeJWT(fmt.Sprintf(
		`{"sub":"12345","exp":%d}`,
		time.Now().Unix()-3600,
	))

	claims, err := ParseJWT(token)
	if err != nil {
		t.Fatal(err)
	}

	if !claims.IsExpired() {
		t.Fatal("Token should be expired")
	}
}

func TestJWTNeedsRefresh(t *testing.T) {
	token := fakeJWT(fmt.Sprintf(
		`{"sub":"12345","exp":%d}`,
		time.Now().Unix()+300,
	))

	claims, err := ParseJWT(token)
	if err != nil {
		t.Fatal(err)
	}

	if !claims.NeedsRefresh(10 * time.Minute) {
		t.Fatal("Token should need refresh")
	}

	if claims.NeedsRefresh(time.Minute) {
		t.Fatal("Token does not need refresh yet")
	}
}

func TestInvalidJWT(t *testing.T) {
	for _, token := range []string{
		"",
		"invalid-token",
		"a.b.c",
		fakeJWT(`{}`),
	} {
		if _, err := ParseJWT(token); err == nil {
			t.Fatalf("Expected invalid JWT error")
		}
	}
}
