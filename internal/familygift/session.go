package familygift

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/abjelosevic88/pocket-homelab-wishlist/internal/store"
)

const RefreshMargin = 10 * time.Minute

type SessionManager struct {
	client *Client
	crypto *Crypto
	store  *store.Store
	mu     sync.Mutex
}

func NewSessionManager(
	client *Client,
	crypto *Crypto,
	st *store.Store,
) *SessionManager {
	return &SessionManager{
		client: client,
		crypto: crypto,
		store:  st,
	}
}

func tokenAAD(userID int64, tokenType string) string {
	return fmt.Sprintf("user:%d:%s", userID, tokenType)
}

func (m *SessionManager) Connect(
	ctx context.Context,
	userID int64,
	refreshToken string,
) (*store.FamilyGiftAccount, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	refreshToken = strings.TrimSpace(refreshToken)

	if userID <= 0 || refreshToken == "" {
		return nil, errors.New("familygift: invalid association")
	}

	claims, err := ParseJWT(refreshToken)
	if err != nil {
		return nil, err
	}

	if claims.IsExpired() {
		return nil, errors.New("familygift: refresh token expired")
	}

	// Family Gift validates the supplied refresh token.
	tokens, err := m.client.RefreshTokens(ctx, refreshToken)
	if err != nil {
		return nil, err
	}

	account := &store.FamilyGiftAccount{
		UserID: userID,
	}

	if err := m.updateTokens(ctx, account, tokens); err != nil {
		return nil, err
	}

	return m.store.GetFamilyGiftAccount(ctx, userID)
}

func (m *SessionManager) updateTokens(
	ctx context.Context,
	account *store.FamilyGiftAccount,
	tokens *Tokens,
) error {
	accessClaims, err := ParseJWT(tokens.Token)
	if err != nil {
		return err
	}

	refreshClaims, err := ParseJWT(tokens.RefreshToken)
	if err != nil {
		return err
	}

	familyGiftID, err := accessClaims.UserID()
	if err != nil {
		return err
	}

	refreshUserID, err := refreshClaims.UserID()
	if err != nil {
		return err
	}

	if familyGiftID != refreshUserID {
		return errors.New("familygift: inconsistent token identities")
	}

	if account.FamilyGiftUserID != 0 &&
		account.FamilyGiftUserID != familyGiftID {
		return errors.New("familygift: unexpected account identity")
	}

	if accessClaims.IsExpired() || refreshClaims.IsExpired() {
		return errors.New("familygift: received expired tokens")
	}

	accessEncrypted, err := m.crypto.Encrypt(
		tokens.Token,
		tokenAAD(account.UserID, "access_token"),
	)
	if err != nil {
		return err
	}

	refreshEncrypted, err := m.crypto.Encrypt(
		tokens.RefreshToken,
		tokenAAD(account.UserID, "refresh_token"),
	)
	if err != nil {
		return err
	}

	account.FamilyGiftUserID = familyGiftID
	account.AccessTokenEncrypted = accessEncrypted
	account.RefreshTokenEncrypted = refreshEncrypted
	account.TokenExpiresAt = accessClaims.Expiration().Format(time.RFC3339)
	account.RefreshExpiresAt = refreshClaims.Expiration().Format(time.RFC3339)
	account.LastRefreshAt = time.Now().UTC().Format(time.RFC3339)

	// Persist rotated tokens even if the caller disconnects.
	saveCtx, cancel := context.WithTimeout(
		context.WithoutCancel(ctx),
		5*time.Second,
	)
	defer cancel()

	return m.store.SaveFamilyGiftAccount(saveCtx, account)
}

func (m *SessionManager) AccessToken(
	ctx context.Context,
	userID int64,
) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	account, err := m.store.GetFamilyGiftAccount(ctx, userID)
	if err != nil {
		return "", err
	}

	expiresAt, err := time.Parse(
		time.RFC3339,
		account.TokenExpiresAt,
	)
	if err != nil {
		return "", err
	}

	if time.Now().Add(RefreshMargin).Before(expiresAt) {
		return m.crypto.Decrypt(
			account.AccessTokenEncrypted,
			tokenAAD(userID, "access_token"),
		)
	}

	refreshToken, err := m.crypto.Decrypt(
		account.RefreshTokenEncrypted,
		tokenAAD(userID, "refresh_token"),
	)
	if err != nil {
		return "", err
	}

	claims, err := ParseJWT(refreshToken)
	if err != nil {
		return "", err
	}

	if claims.IsExpired() {
		return "", errors.New("familygift: reconnection required")
	}

	tokens, err := m.client.RefreshTokens(ctx, refreshToken)
	if err != nil {
		return "", err
	}

	if err := m.updateTokens(ctx, account, tokens); err != nil {
		return "", err
	}

	return tokens.Token, nil
}

func (m *SessionManager) Disconnect(
	ctx context.Context,
	userID int64,
) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	return m.store.DeleteFamilyGiftAccount(ctx, userID)
}

func (m *SessionManager) SetProductLookup(
	ctx context.Context,
	userID int64,
	enabled bool,
) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	return m.store.SetFamilyGiftProductLookup(
		ctx,
		userID,
		enabled,
	)
}

func (m *SessionManager) GetMyHouses(
	ctx context.Context,
	userID int64,
) ([]House, error) {
	token, err := m.AccessToken(ctx, userID)
	if err != nil {
		return nil, err
	}

	return m.client.GetMyHouses(ctx, token)
}

func (m *SessionManager) GetOwnHouses(
	ctx context.Context,
	userID int64,
) (int64, []House, error) {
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

	houses, err := m.client.GetMyHouses(ctx, token)

	return ownID, houses, err
}
