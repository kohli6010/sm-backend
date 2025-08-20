package postgres

import (
	"context"
	"log"
	"time"
	_ "github.com/lib/pq"
	
	"social-media-application-backend/ent"
)

// DBOptions ...
type DBOptions struct {
	DSN           string
	MaxAttempts   int
	InitialDelay  time.Duration
	BackoffFactor float64
}

// ConnectWithRetry opens a Postgres connection, verifies connectivity by opening/rolling back a tx,
// runs schema migrations, and returns the ent.Client. Caller should Close() it on shutdown.
func ConnectWithRetry(ctx context.Context, opt DBOptions) *ent.Client {
	// Defaults
	if opt.DSN == "" {
		opt.DSN = "host=localhost port=5432 user=postgres dbname=smdb password=password sslmode=disable"
	}
	if opt.MaxAttempts <= 0 {
		opt.MaxAttempts = 5
	}
	if opt.InitialDelay <= 0 {
		opt.InitialDelay = 500 * time.Millisecond
	}
	if opt.BackoffFactor <= 1 {
		opt.BackoffFactor = 2.0
	}

	var (
		client   *ent.Client
		err      error
		delay    = opt.InitialDelay
		attempts = 0
	)

	// Retry open + connectivity check (tx open/rollback)
	for {
		attempts++
		client, err = ent.Open("postgres", opt.DSN)
		if err == nil {
			// Connectivity check: begin a tx and rollback immediately.
			if tx, txErr := client.Tx(ctx); txErr == nil {
				_ = tx.Rollback()
				break
			} else {
				err = txErr
				_ = client.Close()
			}
		}

		if attempts >= opt.MaxAttempts {
			log.Fatalf("failed to open/ping DB after %d attempts: %v", attempts, err)
		}

		log.Printf("open/ping DB attempt %d/%d failed: %v; retrying in %s", attempts, opt.MaxAttempts, err, delay)
		select {
		case <-time.After(delay):
			delay = time.Duration(float64(delay) * opt.BackoffFactor)
		case <-ctx.Done():
			log.Fatalf("context canceled while opening DB: %v", ctx.Err())
		}
	}

	// Retry schema creation/migration
	attempts = 0
	delay = opt.InitialDelay

	for {
		attempts++
		if err = client.Schema.Create(ctx); err == nil {
			log.Println("database connection established and schema ready")
			return client
		}

		if attempts >= opt.MaxAttempts {
			_ = client.Close()
			log.Fatalf("failed creating schema after %d attempts: %v", attempts, err)
		}

		log.Printf("schema create attempt %d/%d failed: %v; retrying in %s", attempts, opt.MaxAttempts, err, delay)
		select {
		case <-time.After(delay):
			delay = time.Duration(float64(delay) * opt.BackoffFactor)
		case <-ctx.Done():
			_ = client.Close()
			log.Fatalf("context canceled while creating schema: %v", ctx.Err())
		}
	}
}
