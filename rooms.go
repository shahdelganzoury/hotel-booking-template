package main

import "net/http"

// defaultRooms returns 5 starter rooms so the API works out of the box.
func defaultRooms() []Room {
	return []Room{
		{Number: 101, Type: "Single", Price: 50, Available: true},
		{Number: 102, Type: "Single", Price: 55, Available: true},
		{Number: 201, Type: "Double", Price: 85, Available: true},
		{Number: 202, Type: "Double", Price: 90, Available: false},
		{Number: 301, Type: "Suite", Price: 150, Available: true},
	}
}

// findRoom returns a pointer to the matching room in s.Rooms, or nil if not found.
// Notice it returns `&s.Rooms[i]` (a pointer) so changing `room.Available` updates the real slice!
func (s *Store) findRoom(number int) *Room {
	for i := range s.Rooms {
		if s.Rooms[i].Number == number {
			return &s.Rooms[i]
		}
	}
	return nil
}

// handleRooms handles GET /api/rooms.
//
// TODO #3 (Filter by availability):
// Support `GET /api/rooms?available=true` (and `false`).
// - Hint: use `r.URL.Query().Get("available")` and `strconv.ParseBool(...)`
// - Error handling: if `available` is not "true" or "false" (e.g. `?available=maybe`), return 400 Bad Request.
// - Watch out: start with `filtered := []Room{}` (not `var filtered []Room`) so an empty list
//   encodes as `[]` in JSON instead of `null`.
func (s *Store) handleRooms(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	writeJSON(w, http.StatusOK, s.Rooms)
}
