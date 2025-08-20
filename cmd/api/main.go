package main

import (
	"context"
	"social-media-application-backend/internal/infra/postgres"
)

func main() {
	client := postgres.ConnectWithRetry(context.Background(), postgres.DBOptions{})
	defer client.Close()
	SetupRoutes(client)
}
