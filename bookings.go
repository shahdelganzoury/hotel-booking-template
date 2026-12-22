package main

import "net/http"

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
// TODO #4 (Create a booking):
// 1. Decode JSON body into `var req BookingRequest` using `readJSON(r, &req)`.
//    If it fails (empty/broken JSON or wrong types), return 400 Bad Request.
// 2. Validate with `nights, err := validateBooking(req)` -> 400 Bad Request on error.
// 3. Look up room with `s.findRoom(req.RoomNumber)`:
//    - nil -> 404 Not Found ("room not found")
//    - !room.Available -> 409 Conflict ("room is not available")
// 4. Create the Booking:
//    - ID: `fmt.Sprintf("BK-%03d", len(s.Bookings)+1)`
//    - TotalPrice: `nights * room.Price`
//    - Status: `"confirmed"`
// 5. Set `room.Available = false`, append booking to `s.Bookings`, and call `s.Save()`
//    (return 500 Internal Server Error if Save fails).
// 6. Return `201 Created` (`http.StatusCreated`) with the new Booking.
func (s *Store) handleBookings(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		writeError(w, http.StatusNotImplemented, "POST /api/bookings not implemented yet")
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

// handleBookingByID handles GET and DELETE /api/bookings/{id}.
//
// Hint: extract the ID with `id := strings.TrimPrefix(r.URL.Path, "/api/bookings/")`.
// Return 400 if `id == ""`, and 404 if `s.findBooking(id) == nil`.
//
// TODO #5 (Look up a booking — GET /api/bookings/{id}):
// - Return `200 OK` with the found booking as JSON.
//
// TODO #6 (Cancel a booking — DELETE /api/bookings/{id}):
// - If `booking.Status == "cancelled"`, return 409 Conflict ("booking is already cancelled").
// - Set `booking.Status = "cancelled"`, find its room with `s.findRoom(booking.RoomNumber)`
//   and set `room.Available = true`.
// - Call `s.Save()` (return 500 if Save fails), then return `200 OK` with the updated booking.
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
