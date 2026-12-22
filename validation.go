package main

import (
	"encoding/json"
	"net/http"
)

// Owner: Pricing & Validation

// writeJSON sends a JSON response with the given HTTP status code.
// Study this helper — every handler in the project uses it.
//
// BUG / TODO (Error Handling):
// Right now the error from Encode(data) is ignored with `_ =`.
// If encoding fails, log the error (using the `log` package) instead of ignoring it silently.
func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

// writeError sends a consistent JSON error response: {"error": "..."}.
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, ErrorResponse{Error: message})
}

// Level 2 & 3 TODOs:
// 1. Add a helper to decode a JSON request body safely and handle decoder errors:
//    - Hint: use `json.NewDecoder(r.Body).Decode(&dst)` from `encoding/json`
//    - What if the body is empty, broken JSON, or has the wrong type (e.g. room_number: "abc")?
//      Return 400 Bad Request with a clear error message — never crash or ignore the error.
// 2. Parse and validate check-in / check-out dates (format "YYYY-MM-DD"):
//    - Hint: use `time.Parse("2006-01-02", dateStr)` and `checkOut.After(checkIn)` from `time`
//    - Search: "golang time.Parse YYYY-MM-DD" and "golang difference between two dates in days"
// 3. Calculate total price: nights * room.Price.
// 4. Validate guest name is not empty:
//    - Hint: use `strings.TrimSpace(name) == ""` from `strings`
// 5. Return clear error messages so the frontend can show them directly to the user.
