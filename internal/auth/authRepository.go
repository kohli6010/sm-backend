package auth

import (
    "context"

    "social-media-application-backend/ent"
)

// IAuthRepository ...
type IAuthRepository interface {
	CreateUser(ctx context.Context, email, hashPassword string) (*ent.Sm_users, error)
	GetUserByEmail(ctx context.Context, email string) (*ent.Sm_users, error)
	UpsertUserTokens(ctx context.Context, user *ent.Sm_users, outTokens *TokenPair) (*ent.Sm_user_tokens, error)
	WithTx(tx *ent.Tx) IAuthRepository
}