package auth

import "errors"

// Auth errors exposed by the auth package.
var (
	// ErrEmailAlreadyExists indicates a user with the given email already exists.
	ErrEmailAlreadyExists = errors.New("email already exists")
)
