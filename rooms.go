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
// Level 1 TODO:
// - Support filtering by availability, e.g. GET /api/rooms?available=true
// - Add a handler for viewing a single room by number (e.g. GET /api/rooms/101)
func (s *Store) handleRooms(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	writeJSON(w, http.StatusOK, s.Rooms)
}
