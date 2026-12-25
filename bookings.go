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
func (s *Store) handleBookings(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req BookingRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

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
	if !room.Available {
		writeError(w, http.StatusConflict, "room is not available")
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
		if booking.Status == "cancelled" {
			writeError(w, http.StatusConflict, "booking is already cancelled")
			return
		}
		booking.Status = "cancelled"
		if room := s.findRoom(booking.RoomNumber); room != nil {
			room.Available = true
		}
		if err := s.Save(); err != nil {
			writeError(w, http.StatusInternalServerError, "failed to save cancellation")
			return
		}
		writeJSON(w, http.StatusOK, booking)

	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}
