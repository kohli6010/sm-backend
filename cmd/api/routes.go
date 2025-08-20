package main

import (
	"log"
	"net/http"
	"social-media-application-backend/common"
	"social-media-application-backend/ent"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	httpSwagger "github.com/swaggo/http-swagger"
)

// @title           Social Media Backend API
// @version         1.0
// @description     API documentation for the social media application backend.
// @termsOfService  http://example.com/terms/

// @contact.name   API Support
// @contact.url    http://example.com/support
// @contact.email  support@example.com

// @license.name  MIT
// @license.url   https://opensource.org/licenses/MIT

// @host      localhost:8080
// @BasePath  /api/v1

// @securityDefinitions.apikey  BearerAuth
// @in                          header
// @name                        Authorization
// @description                 Format: Bearer <access_token>

// SetupRoutes ...This is responsible for all the routes which are exposed by the system.
func SetupRoutes(entClient *ent.Client) {
	router := chi.NewRouter()

	router.Use(middleware.Logger)
	addr := ":3000"
	log.Printf("Server is listening on port %v", addr)

	router.Get("/swagger/*", httpSwagger.WrapHandler)
	router.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Pong"))
	})

	// Publicly exposed routes unprotected
	ExposedRoutes(router, entClient)

	// Publicly exposed routes protected
	router.Route("/api/v1", func(r chi.Router) {
		r.Use(common.JWTAuthMiddleware)
		ProtectedRoutes(r, entClient)
	})

	err := http.ListenAndServe(addr, router)
	if err != nil {
		log.Printf("Error: %v", err)
	}
}
