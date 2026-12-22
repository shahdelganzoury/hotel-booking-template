package main

import "net/http"

// Owner: Room Management

// defaultRooms returns starter rooms so the API works on first run.
// Level 1 TODO: expand this list with more room types and prices.
func defaultRooms() []Room {
	return []Room{
		{Number: 101, Type: "Single", Price: 50, Available: true},
		{Number: 102, Type: "Double", Price: 85, Available: true},
		{Number: 201, Type: "Suite", Price: 150, Available: false},
	}
}

// handleRooms handles GET /api/rooms.
// Working example: read this carefully before writing the other handlers.
//
// Level 1 TODOs:
// 1. Support filtering by availability: GET /api/rooms?available=true (or false).
//    - Hint: use `r.URL.Query().Get("available")` and `strconv.ParseBool(...)`
//    - Error handling: what if someone passes `?available=maybe`? Return 400 Bad Request!
//    - Watch out: initialize your filtered slice as `[]Room{}` (not `var filtered []Room`),
//      otherwise an empty result becomes `null` in JSON instead of `[]` and breaks the frontend.
// 2. Add `handleRoomByNumber` for GET /api/rooms/{number} (and wire "/api/rooms/" in main.go).
//    - Hint: use `strings.TrimPrefix(r.URL.Path, "/api/rooms/")` and `strconv.Atoi(...)`
//    - Error handling: return 400 if the number isn't a valid integer, and 404 if no room matches.
// 3. Add a helper `findRoom(number int) *Room` returning `&s.Rooms[i]` (a pointer, not a copy!)
//    so bookings.go can flip `room.Available` when booking or cancelling.
func (s *Store) handleRooms(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	writeJSON(w, http.StatusOK, s.Rooms)
}
