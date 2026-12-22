package main

import (
	"encoding/json"
	"net/http"
)

// Owner: Pricing & Validation

// writeJSON sends a JSON response with the given HTTP status code.
// Study this helper — every handler in the project uses it.
func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

// writeError sends a consistent JSON error response: {"error": "..."}.
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, ErrorResponse{Error: message})
}

// Level 2 & 3 TODO:
// - Parse and validate check-in / check-out dates (format YYYY-MM-DD, check-out after check-in)
// - Calculate nights * room.Price
// - Validate guest name is not empty and room exists & is available
// Return clear error messages so the frontend can display them directly.
