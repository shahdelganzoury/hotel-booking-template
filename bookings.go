package main

import (
	"fmt"
	"net/http"
	"strings"
)

// findBooking returns a pointer to the matching booking in s.Bookings, or nil if not found.
func (s *Store) findBooking(id string) *Booking {
	for i := range s.Bookings {
		if s.Bookings[i].ID == id {
			return &s.Bookings[i]
		}
	}
	return nil
}

// handleBookings handles POST /api/bookings.
//
// BUG #7 (Two small bugs here):
// 1. `readJSON(r, &req)` error is ignored with `_ =` — if the body is empty or broken JSON,
//    return 400 Bad Request ("invalid JSON body") instead of continuing.
// 2. There is no check for `!room.Available` — booking an already-occupied room should
//    return 409 Conflict (`http.StatusConflict`, "room is not available").
func (s *Store) handleBookings(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req BookingRequest
	_ = readJSON(r, &req)

	nights, err := validateBooking(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	room := s.findRoom(req.RoomNumber)
	if room == nil {
		writeError(w, http.StatusNotFound, "room not found")
		return
	}

	booking := Booking{
		ID:         fmt.Sprintf("BK-%03d", len(s.Bookings)+1),
		GuestName:  strings.TrimSpace(req.GuestName),
		GuestEmail: strings.TrimSpace(req.GuestEmail),
		RoomNumber: room.Number,
		CheckIn:    req.CheckIn,
		CheckOut:   req.CheckOut,
		TotalPrice: nights * room.Price,
		Status:     "confirmed",
	}

	room.Available = false
	s.Bookings = append(s.Bookings, booking)
	if err := s.Save(); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to save booking")
		return
	}

	writeJSON(w, http.StatusCreated, booking)
}

// handleBookingByID handles GET and DELETE /api/bookings/{id}.
//
// BUG #8 (Two small bugs in the DELETE case):
// 1. Cancelling an already-cancelled booking succeeds instead of returning 409 Conflict
//    (`http.StatusConflict`, "booking is already cancelled").
// 2. Cancelling a booking does not free the room! Find the room with `s.findRoom(booking.RoomNumber)`
//    and set `room.Available = true` before calling `s.Save()`.
func (s *Store) handleBookingByID(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/bookings/")
	if id == "" {
		writeError(w, http.StatusBadRequest, "booking ID is required")
		return
	}

	booking := s.findBooking(id)
	if booking == nil {
		writeError(w, http.StatusNotFound, "booking not found")
		return
	}

	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, booking)

	case http.MethodDelete:
		booking.Status = "cancelled"
		if err := s.Save(); err != nil {
			writeError(w, http.StatusInternalServerError, "failed to save cancellation")
			return
		}
		writeJSON(w, http.StatusOK, booking)

	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}
