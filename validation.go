package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"
)

// writeJSON sends a JSON response with the given HTTP status code.
func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("writeJSON encode error: %v", err)
	}
}

// writeError sends a consistent JSON error response: {"error": "..."}.
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, ErrorResponse{Error: message})
}

// readJSON decodes a JSON request body into dst.
func readJSON(r *http.Request, dst any) error {
	return json.NewDecoder(r.Body).Decode(dst)
}

// calculateNights parses YYYY-MM-DD dates and returns the number of nights.
func calculateNights(checkIn, checkOut string) (int, error) {
	in, err := time.Parse("2006-01-02", checkIn)
	if err != nil {
		return 0, errors.New("invalid check_in date (use YYYY-MM-DD)")
	}
	out, err := time.Parse("2006-01-02", checkOut)
	if err != nil {
		return 0, errors.New("invalid check_out date (use YYYY-MM-DD)")
	}
	if !out.After(in) {
		return 0, errors.New("check_out must be after check_in")
	}
	return int(out.Sub(in).Hours() / 24), nil
}

// validateBooking checks the booking request fields and returns the number of nights.
func validateBooking(req BookingRequest) (int, error) {
	if strings.TrimSpace(req.GuestName) == "" {
		return 0, errors.New("guest_name is required")
	}
	return calculateNights(req.CheckIn, req.CheckOut)
}
