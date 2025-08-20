package user

import (
	"context"
	"social-media-application-backend/ent"
)

type IUserRepository interface {
	UpdateUserById(ctx context.Context, userID int, name string, age int, dob string) (*ent.Sm_users, error)
	WithTx(tx *ent.Tx) IUserRepository

}