package main

import (
	"social-media-application-backend/ent"
	"social-media-application-backend/internal/auth"

	"github.com/go-chi/chi/v5"
)

// ExposedRoutes ... These routes don't need token to work with.
func ExposedRoutes(router *chi.Mux, entClient *ent.Client) {
	authRepo := auth.NewAuthRepository(entClient)
	authService := auth.NewAuthService(entClient, authRepo)
	router.Post("/auth/register", auth.CreatePostRegisterUserEndpoint(authService))
}