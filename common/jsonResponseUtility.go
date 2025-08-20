package common

import (
	"encoding/json"
	"net/http"
)

// WriteJSONCode writes a JSON response with the given HTTP status code.
// - Sets Content-Type to application/json; charset=utf-8
// - If status is 204 (No Content) or response is nil, it writes no body
// - On JSON encoding error, it returns a 500 with a minimal error payload
func WriteJSONCode(w http.ResponseWriter, status int, response interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)

	// No body for 204 or when response is nil
	if status == http.StatusNoContent || response == nil {
		return
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		// If encoding fails, attempt a minimal error response
		http.Error(w, `{"error":"failed to encode response"}`, http.StatusInternalServerError)
	}
}