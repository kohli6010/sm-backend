package user

import (
	"context"
	"social-media-application-backend/ent"
)

type UserRepository struct {
	root  *ent.Client
	users *ent.SmUsersClient
}

// NewUserRepository creates a repo backed by the base Ent client.
func NewUserRepository(c *ent.Client) *UserRepository {
	return &UserRepository{
		root:  c,
		users: c.Sm_users,
	}
}

// WithTx returns a repo bound to the provided transaction.
func (r *UserRepository) WithTx(tx *ent.Tx) IUserRepository {
	return &UserRepository{
		root:   r.root,
		users:  tx.Sm_users,
	}
}


// UpdateUserById ...
func (r *UserRepository) UpdateUserById(ctx context.Context, userID int, name string, age int, dob string) (*ent.Sm_users, error) {
	user, err := r.users.UpdateOneID(userID).SetName(name).SetAge(age).SetDob(dob).Save(ctx)

	if err != nil {
		return nil, err
	}

	return user, nil
}