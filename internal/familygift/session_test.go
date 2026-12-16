package familygift

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"path/filepath"
	"testing"
	"time"

	"github.com/abjelosevic88/pocket-homelab-wishlist/internal/store"
)

func TestSessionManager(t *testing.T) {
	ctx := context.Background()

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	st, err := store.Open(
		filepath.Join(t.TempDir(), "test.db"),
		logger,
	)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	_, err = st.DB.ExecContext(ctx, `
INSERT INTO users (id, email, name)
VALUES
(1, 'user1@example.com', 'User 1'),
(2, 'user2@example.com', 'User 2')
`)
	if err != nil {
		t.Fatal(err)
	}

	key := base64.StdEncoding.EncodeToString(make([]byte, 32))

	crypto, err := NewCrypto(key)
	if err != nil {
		t.Fatal(err)
	}

	now := time.Now().Unix()

	initialRefresh := fakeJWT(fmt.Sprintf(
		`{"sub":"12345","exp":%d,"jti":"initial"}`,
		now+86400,
	))

	calls := 0

	client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls++

		if r.URL.Path != "/auth/refreshAuthToken" ||
			r.Method != http.MethodPost ||
			r.Header.Get("refreshToken") == "" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		_ = json.NewEncoder(w).Encode(Tokens{
			Token: fakeJWT(fmt.Sprintf(
				`{"sub":"12345","exp":%d,"jti":"access-%d"}`,
				now+86400, calls,
			)),
			RefreshToken: fakeJWT(fmt.Sprintf(
				`{"sub":"12345","exp":%d,"jti":"refresh-%d"}`,
				now+5184000, calls,
			)),
		})
	})

	manager := NewSessionManager(client, crypto, st)

	var firstAccess string
	var firstRefresh string

	t.Run("Connect", func(t *testing.T) {
		account, err := manager.Connect(ctx, 1, initialRefresh)
		if err != nil {
			t.Fatal(err)
		}

		if account.FamilyGiftUserID != 12345 {
			t.Fatal("Unexpected Family Gift user")
		}

		if calls != 1 {
			t.Fatal("Expected one refresh request")
		}

		firstRefresh, err = crypto.Decrypt(
			account.RefreshTokenEncrypted,
			tokenAAD(1, "refresh_token"),
		)
		if err != nil {
			t.Fatal(err)
		}
	})

	t.Run("ReuseValidToken", func(t *testing.T) {
		firstAccess, err = manager.AccessToken(ctx, 1)
		if err != nil {
			t.Fatal(err)
		}

		if firstAccess == "" || calls != 1 {
			t.Fatal("Valid token should be reused")
		}
	})

	t.Run("UserIsolation", func(t *testing.T) {
		_, err := manager.AccessToken(ctx, 2)

		if !errors.Is(err, store.ErrNotFound) {
			t.Fatalf("Expected ErrNotFound, got %v", err)
		}
	})

	t.Run("EnableProductLookup", func(t *testing.T) {
		if err := manager.SetProductLookup(ctx, 1, true); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("AutomaticRefresh", func(t *testing.T) {
		_, err := st.DB.ExecContext(ctx, `
UPDATE familygift_accounts
SET token_expires_at = ?
WHERE user_id = 1
`, time.Now().Add(-time.Hour).UTC().Format(time.RFC3339))
		if err != nil {
			t.Fatal(err)
		}

		token, err := manager.AccessToken(ctx, 1)
		if err != nil {
			t.Fatal(err)
		}

		if token == firstAccess || calls != 2 {
			t.Fatal("Access token was not refreshed")
		}

		account, err := st.GetFamilyGiftAccount(ctx, 1)
		if err != nil {
			t.Fatal(err)
		}

		if !account.ProductLookupEnabled {
			t.Fatal("Product lookup setting was lost")
		}

		refresh, err := crypto.Decrypt(
			account.RefreshTokenEncrypted,
			tokenAAD(1, "refresh_token"),
		)
		if err != nil {
			t.Fatal(err)
		}

		if refresh == firstRefresh {
			t.Fatal("Refresh token was not rotated")
		}
	})

	t.Run("ExpiredRefreshToken", func(t *testing.T) {
		expired := fakeJWT(fmt.Sprintf(
			`{"sub":"67890","exp":%d}`,
			now-3600,
		))

		_, err := manager.Connect(ctx, 2, expired)

		if err == nil {
			t.Fatal("Expired refresh token was accepted")
		}

		if calls != 2 {
			t.Fatal("Expired token should not be sent")
		}
	})

	t.Run("Disconnect", func(t *testing.T) {
		if err := manager.Disconnect(ctx, 1); err != nil {
			t.Fatal(err)
		}

		_, err := manager.AccessToken(ctx, 1)

		if !errors.Is(err, store.ErrNotFound) {
			t.Fatal("Account was not disconnected")
		}
	})
}
