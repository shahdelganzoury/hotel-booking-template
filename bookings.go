package main

import "net/http"

// Owner: Guest & Booking Management

// handleBookings handles collection routes for /api/bookings.
//
// Level 2 TODO (POST /api/bookings):
// 1. Decode the JSON request body into a struct using `json.NewDecoder(r.Body).Decode(&req)`.
//    - Error handling: if Decode returns an error, return 400 Bad Request (do not ignore it!).
//    - Search: "golang json.NewDecoder r.Body error handling"
// 2. Validate guest name and dates using helpers from validation.go (400 on bad input).
// 3. Find the room: return 404 if it doesn't exist, 409 Conflict if it isn't available.
// 4. Generate a booking ID (e.g. `fmt.Sprintf("BK-%03d", len(s.Bookings)+1)`),
//    calculate TotalPrice, set Status to "confirmed", mark room.Available = false,
//    append to s.Bookings, and call s.Save() (return 500 if Save fails).
// 5. Return 201 Created (`http.StatusCreated`) with the new Booking.
func (s *Store) handleBookings(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		writeError(w, http.StatusNotImplemented, "POST /api/bookings not implemented yet")
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

// handleBookingByID handles single-booking routes for /api/bookings/{id}.
//
// Hint: extract the ID with `strings.TrimPrefix(r.URL.Path, "/api/bookings/")`.
// Error handling: if the ID is empty, return 400 Bad Request. If not found, return 404 Not Found.
//
// Level 2 TODO (GET /api/bookings/{id}):
// - Find and return the booking as JSON (200 OK), or 404 if not found.
//
// Level 3 TODO (DELETE /api/bookings/{id}):
// - If the booking is already cancelled, return 409 Conflict (do not cancel it twice).
// - Mark booking.Status = "cancelled", find its room and set room.Available = true,
//   call s.Save() (handle any save error!), and return 200 OK with the updated booking.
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
