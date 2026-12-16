package store

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"path/filepath"
	"testing"
)

func TestFamilyGiftAccount(t *testing.T) {
	ctx := context.Background()

	log := slog.New(slog.NewTextHandler(io.Discard, nil))

	s, err := Open(
		filepath.Join(t.TempDir(), "test.db"),
		log,
	)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	// Create two independent Pocket users.
	_, err = s.DB.ExecContext(ctx, `
INSERT INTO users (id, email, name)
VALUES
(1, 'user1@example.com', 'User 1'),
(2, 'user2@example.com', 'User 2')
`)
	if err != nil {
		t.Fatal(err)
	}

	account := &FamilyGiftAccount{
		UserID:                1,
		FamilyGiftUserID:      12345,
		Username:              "Test user",
		AccessTokenEncrypted:  []byte("encrypted-access"),
		RefreshTokenEncrypted: []byte("encrypted-refresh"),
		TokenExpiresAt:        "2026-12-15T12:00:00Z",
		RefreshExpiresAt:      "2027-02-12T12:00:00Z",
		ProductLookupEnabled:  false,
	}

	t.Run("Create", func(t *testing.T) {
		if err := s.SaveFamilyGiftAccount(ctx, account); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("Read", func(t *testing.T) {
		a, err := s.GetFamilyGiftAccount(ctx, 1)
		if err != nil {
			t.Fatal(err)
		}

		if a.FamilyGiftUserID != 12345 ||
			a.Username != "Test user" {
			t.Fatal("Unexpected account")
		}

		if !bytes.Equal(
			a.AccessTokenEncrypted,
			account.AccessTokenEncrypted,
		) {
			t.Fatal("Unexpected access token")
		}
	})

	t.Run("UserIsolation", func(t *testing.T) {
		_, err := s.GetFamilyGiftAccount(ctx, 2)

		if !errors.Is(err, ErrNotFound) {
			t.Fatalf("Expected ErrNotFound, got %v", err)
		}
	})

	t.Run("DuplicateAccount", func(t *testing.T) {
		duplicate := *account
		duplicate.UserID = 2

		err := s.SaveFamilyGiftAccount(ctx, &duplicate)

		if !errors.Is(err, ErrConflict) {
			t.Fatalf("Expected ErrConflict, got %v", err)
		}
	})

	t.Run("Update", func(t *testing.T) {
		before, err := s.GetFamilyGiftAccount(ctx, 1)
		if err != nil {
			t.Fatal(err)
		}

		account.Username = "Updated user"

		if err := s.SaveFamilyGiftAccount(ctx, account); err != nil {
			t.Fatal(err)
		}

		a, err := s.GetFamilyGiftAccount(ctx, 1)
		if err != nil {
			t.Fatal(err)
		}

		if a.Username != "Updated user" {
			t.Fatal("Account was not updated")
		}

		if a.CreatedAt != before.CreatedAt {
			t.Fatal("Creation date was changed")
		}
	})

	t.Run("ProductLookup", func(t *testing.T) {
		err := s.SetFamilyGiftProductLookup(ctx, 1, true)
		if err != nil {
			t.Fatal(err)
		}

		a, err := s.GetFamilyGiftAccount(ctx, 1)
		if err != nil {
			t.Fatal(err)
		}

		if !a.ProductLookupEnabled {
			t.Fatal("Product lookup was not enabled")
		}
	})

	t.Run("TokenPrivacy", func(t *testing.T) {
		a, err := s.GetFamilyGiftAccount(ctx, 1)
		if err != nil {
			t.Fatal(err)
		}

		data, err := json.Marshal(a)
		if err != nil {
			t.Fatal(err)
		}

		var fields map[string]json.RawMessage
		if err := json.Unmarshal(data, &fields); err != nil {
			t.Fatal(err)
		}

		for _, field := range []string{
			"AccessTokenEncrypted",
			"RefreshTokenEncrypted",
			"access_token_encrypted",
			"refresh_token_encrypted",
		} {
			if _, exists := fields[field]; exists {
				t.Fatalf("Private field exposed: %s", field)
			}
		}
	})

	t.Run("Delete", func(t *testing.T) {
		if err := s.DeleteFamilyGiftAccount(ctx, 1); err != nil {
			t.Fatal(err)
		}

		_, err := s.GetFamilyGiftAccount(ctx, 1)

		if !errors.Is(err, ErrNotFound) {
			t.Fatalf("Expected ErrNotFound, got %v", err)
		}
	})

	t.Run("CascadeDelete", func(t *testing.T) {
		if err := s.SaveFamilyGiftAccount(ctx, account); err != nil {
			t.Fatal(err)
		}

		_, err := s.DB.ExecContext(ctx,
			"DELETE FROM users WHERE id = ?", 1)
		if err != nil {
			t.Fatal(err)
		}

		_, err = s.GetFamilyGiftAccount(ctx, 1)

		if !errors.Is(err, ErrNotFound) {
			t.Fatal("Association was not deleted")
		}
	})
}
