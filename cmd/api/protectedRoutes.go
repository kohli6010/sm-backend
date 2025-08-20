package main

import (
	"social-media-application-backend/ent"
	"social-media-application-backend/internal/user"

	"github.com/go-chi/chi/v5"
)

// ProtectedRoutes ... These routes need token to work with.
func ProtectedRoutes(router chi.Router, entClient *ent.Client) {
	userRepo := user.NewUserRepository(entClient)
	userService := user.NewUserService(entClient, userRepo)
	router.Patch("/update", user.CreatePostRegisterUserEndpoint(userService))
}