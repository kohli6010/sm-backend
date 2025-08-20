package auth

import (
	"context"
	"log"
	"social-media-application-backend/ent"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type IAuthService interface {
	CreateUser(ctx context.Context, req CreateUserRequest) (*AuthResponse, error)
}

type authService struct {
	entClient *ent.Client
	authRepo  *AuthRepository
}

func NewAuthService(entClient *ent.Client, authRepo *AuthRepository) IAuthService {
	return &authService{
		entClient: entClient,
		authRepo:  authRepo,
	}
}

// CreateUser ...
func (a *authService) CreateUser(ctx context.Context, req CreateUserRequest) (*AuthResponse, error) {
	const functionName = "CreateUser"

	if req.Email == "" || req.Password == "" {
		log.Printf("Please provide the email and password in %v", functionName)
		return nil, nil
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("Error while hashing password %v", err)
		return nil, err
	}

	tx, err := a.entClient.Tx(ctx)
	if err != nil {
		log.Printf("Error while getting transaction %v", err)
		return nil, err
	}

	defer func() {
		_ = tx.Rollback()
	}()

	txRepo := a.authRepo.WithTx(tx)

	if _, err := txRepo.GetUserByEmail(ctx, req.Email); err == nil {
		log.Printf("Email already exists")
		return nil, ErrEmailAlreadyExists
	}

	user, err := txRepo.CreateUser(ctx, req.Email, string(hashedPassword))
	if err != nil {
		log.Printf("Error while creating user... %v", err)
		return nil, err
	}

	log.Printf("created user: id=%v email=%s", user.ID, user.Email)

	tokenPair := &TokenPair{}
	_, err = txRepo.UpsertUserTokens(ctx, user, tokenPair)
	if err != nil {
		log.Printf("Error while creating tokens... %v", err)
		return nil, err
	}

	resp := &AuthResponse{
		AccessToken:           tokenPair.AccessToken,
		RefreshToken:          tokenPair.RefreshToken,
		AccessTokenExpiresAt:  tokenPair.AccessExpiresAt.Format(time.RFC1123),
		RefreshTokenExpiresAt: tokenPair.RefreshExpiresAt.Format(time.RFC1123),
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return resp, nil
}