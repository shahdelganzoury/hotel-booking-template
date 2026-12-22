package main

import "net/http"

// Owner: Guest & Booking Management

// handleBookings handles collection routes for /api/bookings.
// Level 2 TODO:
// - POST /api/bookings: decode JSON body, validate using validation.go,
//   compute total price, mark room unavailable, generate booking ID,
//   save to store, and return 201 Created with the new Booking.
func (s *Store) handleBookings(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		writeError(w, http.StatusNotImplemented, "POST /api/bookings not implemented yet")
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

// handleBookingByID handles single-booking routes for /api/bookings/{id}.
// Level 2 TODO:
// - GET /api/bookings/{id}: find and return the booking, or 404 if not found.
// Level 3 TODO:
// - DELETE /api/bookings/{id}: cancel the booking, free the room,
//   and return an error if it does not exist or is already cancelled.
func (s *Store) handleBookingByID(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeError(w, http.StatusNotImplemented, "GET /api/bookings/{id} not implemented yet")
	case http.MethodDelete:
		writeError(w, http.StatusNotImplemented, "DELETE /api/bookings/{id} not implemented yet")
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}
