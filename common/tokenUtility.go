package common

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type ctxKey string

const jwtClaimsKey ctxKey = "jwtClaims"

var AccessTokenSecret = []byte("change-me-in-config")

// GenerateSecureToken ...
func GenerateSecureToken(nBytes int) (string, error) {
	b := make([]byte, nBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// HashToken ...
func HashToken(plaintext string) string {
	sum := sha256.Sum256([]byte(plaintext))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}


// SignAccessJWT issues an HS256 JWT access token for the given userID that expires at exp.
// It returns the signed token string and the generated jti (unique token ID).
func SignAccessJWT(userID int, exp time.Time) (string, string, error) {
	now := time.Now().UTC()

	jti, err := generateJTI(16)
	if err != nil {
		return "", "", fmt.Errorf("generate jti: %w", err)
	}

	claims := jwt.MapClaims{
		"sub": fmt.Sprintf("%d", userID),
		"iat": now.Unix(),
		"exp": exp.UTC().Unix(),
		"jti": jti,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(AccessTokenSecret)
	if err != nil {
		return "", "", fmt.Errorf("sign jwt: %w", err)
	}

	return signed, jti, nil
}

func generateJTI(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// GetUserIDFromContext extracts the numeric user ID from JWT claims (sub) stored in ctx.
// Returns an error if claims are missing/invalid or sub isn't a positive integer.
func GetUserIDFromContext(ctx context.Context) (int, error) {
	val := ctx.Value(jwtClaimsKey)
	if val == nil {
		return 0, errors.New("jwt claims not found in context")
	}

	claims, ok := val.(jwt.MapClaims)
	if !ok {
		return 0, errors.New("invalid jwt claims type in context")
	}

	raw, ok := claims["sub"]
	if !ok {
		return 0, errors.New("missing sub claim")
	}

	switch v := raw.(type) {
	case string:
		uid, err := strconv.Atoi(v)
		if err != nil || uid <= 0 {
			return 0, errors.New("invalid sub claim (not a positive integer)")
		}
		return uid, nil
	case float64:
		uid := int(v)
		if uid <= 0 {
			return 0, errors.New("invalid sub claim (non-positive)")
		}
		return uid, nil
	default:
		s := fmt.Sprintf("%v", v)
		uid, err := strconv.Atoi(s)
		if err != nil || uid <= 0 {
			return 0, errors.New("invalid sub claim type")
		}
		return uid, nil
	}
}

// JWTAuthMiddleware validates a Bearer token from Authorization header,
// and stores jwt.MapClaims in the request context on success.
func JWTAuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw := extractBearer(r.Header.Get("Authorization"))
		if raw == "" {
			http.Error(w, "missing or invalid Authorization header", http.StatusUnauthorized)
			return
		}

		parser := jwt.NewParser()
		token, err := parser.Parse(raw, func(t *jwt.Token) (interface{}, error) {
			// HS256 secret from your config
			return AccessTokenSecret, nil
		})
		if err != nil || !token.Valid {
			http.Error(w, "invalid token", http.StatusUnauthorized)
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			http.Error(w, "invalid claims", http.StatusUnauthorized)
			return
		}

		// Optional: verify exp/nbf via jwt claims validation if not already enforced by the parser.
		// jwt/v5 can validate RegisteredClaims; with MapClaims you can call claims.Valid() if you set required options.

		ctx := context.WithValue(r.Context(), jwtClaimsKey, claims)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func extractBearer(h string) string {
	// Expect exactly: "Bearer <token>"
	if h == "" {
		return ""
	}
	parts := strings.SplitN(h, " ", 2)
	if len(parts) != 2 {
		return ""
	}
	if !strings.EqualFold(parts[0], "Bearer") {
		return ""
	}
	return strings.TrimSpace(parts[1])
}