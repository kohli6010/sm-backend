package user

import (
	"context"
	"log"
	"social-media-application-backend/common"
	"social-media-application-backend/ent"
	"time"
)

type IUserService interface {
	UpdateUser(ctx context.Context, userID int, req UpdateUserRequest) error
}

type userService struct {
	entClient *ent.Client
	userRepo UserRepository
}

func NewUserService(entClient *ent.Client, userRepo *UserRepository) IUserService {
	return &userService{
		entClient: entClient,
		userRepo:  *userRepo,
	}
}

// UpdateUser ...
func (a *userService) UpdateUser(ctx context.Context, userID int, req UpdateUserRequest) error {
	age, err := common.AgeYears(req.DOB, time.Now().Format("2006-01-02"))
	if err != nil {
		log.Printf("Error while parsing age: %v", err)
		return err
	}

	_, err = a.userRepo.UpdateUserById(ctx, userID, req.Name, age, req.DOB)
	if err != nil {
		log.Printf("Error while updating user: %v", err)
		return err
	}

	return nil
}
