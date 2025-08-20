package auth

import (
	"context"
	"fmt"
	"time"

	"social-media-application-backend/common"
	"social-media-application-backend/common/constants"
	"social-media-application-backend/ent"
	"social-media-application-backend/ent/sm_users"
	"social-media-application-backend/ent/sm_user_tokens"
)

// AuthRepository uses the actual generated clients exposed as fields on *ent.Client and *ent.Tx.
type AuthRepository struct {
	root *ent.Client

	// active entity client to use (can be from root or from tx)
	users  *ent.SmUsersClient
	tokens *ent.SmUserTokensClient
}

// NewAuthRepository creates a repo backed by the base Ent client.
func NewAuthRepository(c *ent.Client) *AuthRepository {
	return &AuthRepository{
		root:   c,
		users:  c.Sm_users,
		tokens: c.Sm_user_tokens,
	}
}

// WithTx returns a repo bound to the provided transaction.
func (r *AuthRepository) WithTx(tx *ent.Tx) IAuthRepository {
	return &AuthRepository{
		root:   r.root,
		users:  tx.Sm_users,
		tokens: tx.Sm_user_tokens,
	}
}

func (r *AuthRepository) CreateUser(ctx context.Context, email, hashPassword string) (*ent.Sm_users, error) {
	return r.users.
		Create().
		SetEmail(email).
		SetPassword(hashPassword).
		Save(ctx)
}

// GetUserByEmail fetches a user by its unique email.
func (r *AuthRepository) GetUserByEmail(ctx context.Context, email string) (*ent.Sm_users, error) {
	return r.users.
		Query().
		Where(sm_users.EmailEQ(email)).
		Only(ctx)
}

func (r *AuthRepository) UpsertUserTokens(ctx context.Context, user *ent.Sm_users, outTokens *TokenPair) (*ent.Sm_user_tokens, error) {
	now := time.Now().UTC()
	accessExp := now.Add(constants.AccessTTL)
	refreshExp := now.Add(constants.RefreshTTL)

	// 1) Generate JWT access token (short-lived)
	accessToken, _, err := common.SignAccessJWT(user.ID, accessExp) // implement using your JWT lib/secret
	if err != nil {
		return nil, fmt.Errorf("sign access jwt: %w", err)
	}

	// 2) Generate secure random refresh token (long-lived, opaque)
	refreshToken, err := common.GenerateSecureToken(48)
	if err != nil {
		return nil, fmt.Errorf("generate refresh token: %w", err)
	}
	refreshHash := common.HashToken(refreshToken)

	// Choose one revocation strategy:

	// A) Soft-revoke existing valid tokens (if you have a revoked_at column):
	_, _ = r.tokens.
		Update().
		Where(
			sm_user_tokens.UserID(user.ID),
			sm_user_tokens.RefreshExpiresAtGT(now),
		).
		Save(ctx)

	_, _ = r.tokens.Delete().Where(sm_user_tokens.UserID(user.ID)).Exec(ctx)

	// 3) Create the new token row
	row, err := r.tokens.
		Create().
		SetUserID(user.ID).                       // adjust if your setter is SetSmUserID
		SetSmUser(user).
		SetAccessExpiresAt(accessExp).
		SetRefreshExpiresAt(refreshExp).
		SetRefreshToken(refreshHash).           // store hash, not plaintext
		SetAccessToken(accessToken).
		// Optionally store JWT jti if your SignAccessJWT returns it
		// .SetAccessJti(jti)
		Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("create token row: %w", err)
	}

	// 4) Return plaintext tokens to caller via outTokens
	if outTokens != nil {
		outTokens.AccessToken = accessToken
		outTokens.RefreshToken = refreshToken
		outTokens.AccessExpiresAt = accessExp
		outTokens.RefreshExpiresAt = refreshExp
	}

	return row, nil
}