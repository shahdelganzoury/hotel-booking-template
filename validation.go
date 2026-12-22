package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"
)

// writeJSON sends a JSON response with the given HTTP status code.
//
// BUG #3 (Ignored error):
// The error from `Encode(data)` is silently ignored with `_ =`.
// Check it and log it with `log.Printf(...)` if encoding fails.
func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

// writeError sends a consistent JSON error response: {"error": "..."}.
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, ErrorResponse{Error: message})
}

// readJSON decodes a JSON request body into dst.
// Study how bookings.go calls this — if it returns an error, reply with 400 Bad Request!
func readJSON(r *http.Request, dst any) error {
	return json.NewDecoder(r.Body).Decode(dst)
}

// calculateNights parses YYYY-MM-DD dates and returns the number of nights.
//
// TODO #1 (Validation):
// Right now this parses both dates, but does NOT reject check_out <= check_in!
// Add a check using `out.After(in)` and return an error if check_out is not after check_in.
func calculateNights(checkIn, checkOut string) (int, error) {
	in, err := time.Parse("2006-01-02", checkIn)
	if err != nil {
		return 0, errors.New("invalid check_in date (use YYYY-MM-DD)")
	}
	out, err := time.Parse("2006-01-02", checkOut)
	if err != nil {
		return 0, errors.New("invalid check_out date (use YYYY-MM-DD)")
	}
	return int(out.Sub(in).Hours() / 24), nil
}

// validateBooking checks the request fields and returns the number of nights.
//
// TODO #2 (Validation):
// Reject an empty guest name (`strings.TrimSpace(req.GuestName) == ""`),
// then call `calculateNights(req.CheckIn, req.CheckOut)`.
func validateBooking(req BookingRequest) (int, error) {
	return calculateNights(req.CheckIn, req.CheckOut)
}
