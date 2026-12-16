package store

import "context"

type FamilyGiftAccount struct {
	UserID                int64  `json:"-"`
	FamilyGiftUserID      int64  `json:"familygift_user_id"`
	Username              string `json:"username"`
	AccessTokenEncrypted  []byte `json:"-"`
	RefreshTokenEncrypted []byte `json:"-"`
	TokenExpiresAt        string `json:"token_expires_at"`
	RefreshExpiresAt      string `json:"refresh_expires_at"`
	ProductLookupEnabled  bool   `json:"product_lookup_enabled"`
	LastRefreshAt         string `json:"last_refresh_at"`
	CreatedAt             string `json:"created_at"`
	UpdatedAt             string `json:"updated_at"`
}

func (s *Store) GetFamilyGiftAccount(
	ctx context.Context,
	userID int64,
) (*FamilyGiftAccount, error) {
	var a FamilyGiftAccount

	err := s.DB.QueryRowContext(ctx, `
SELECT user_id,
       familygift_user_id,
       username,
       access_token_encrypted,
       refresh_token_encrypted,
       token_expires_at,
       refresh_expires_at,
       product_lookup_enabled,
       last_refresh_at,
       created_at,
       updated_at
FROM familygift_accounts
WHERE user_id = ?
`, userID).Scan(
		&a.UserID,
		&a.FamilyGiftUserID,
		&a.Username,
		&a.AccessTokenEncrypted,
		&a.RefreshTokenEncrypted,
		&a.TokenExpiresAt,
		&a.RefreshExpiresAt,
		&a.ProductLookupEnabled,
		&a.LastRefreshAt,
		&a.CreatedAt,
		&a.UpdatedAt,
	)

	if err != nil {
		return nil, notFound(err)
	}

	return &a, nil
}

func (s *Store) SaveFamilyGiftAccount(
	ctx context.Context,
	a *FamilyGiftAccount,
) error {
	now := Now()

	_, err := s.DB.ExecContext(ctx, `
INSERT INTO familygift_accounts (
user_id,
familygift_user_id,
username,
access_token_encrypted,
refresh_token_encrypted,
token_expires_at,
refresh_expires_at,
product_lookup_enabled,
last_refresh_at,
created_at,
updated_at
)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(user_id) DO UPDATE SET
familygift_user_id = excluded.familygift_user_id,
username = excluded.username,
access_token_encrypted = excluded.access_token_encrypted,
refresh_token_encrypted = excluded.refresh_token_encrypted,
token_expires_at = excluded.token_expires_at,
refresh_expires_at = excluded.refresh_expires_at,
product_lookup_enabled = excluded.product_lookup_enabled,
last_refresh_at = excluded.last_refresh_at,
updated_at = excluded.updated_at
`,
		a.UserID,
		a.FamilyGiftUserID,
		a.Username,
		a.AccessTokenEncrypted,
		a.RefreshTokenEncrypted,
		a.TokenExpiresAt,
		a.RefreshExpiresAt,
		boolInt(a.ProductLookupEnabled),
		a.LastRefreshAt,
		now,
		now,
	)

	return conflict(err)
}

func (s *Store) DeleteFamilyGiftAccount(
	ctx context.Context,
	userID int64,
) error {
	_, err := s.DB.ExecContext(ctx, `
DELETE FROM familygift_accounts
WHERE user_id = ?
`, userID)

	return err
}

func (s *Store) SetFamilyGiftProductLookup(
	ctx context.Context,
	userID int64,
	enabled bool,
) error {
	result, err := s.DB.ExecContext(ctx, `
UPDATE familygift_accounts
SET product_lookup_enabled = ?,
    updated_at = ?
WHERE user_id = ?
`, boolInt(enabled), Now(), userID)

	if err != nil {
		return err
	}

	count, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if count == 0 {
		return ErrNotFound
	}

	return nil
}
