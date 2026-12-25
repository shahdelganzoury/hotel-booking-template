package main

import (
	"net/http"
	"strconv"
)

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
// Notice it returns `&s.Rooms[i]` (a pointer) so changing `room.Available` updates the real slice.
func (s *Store) findRoom(number int) *Room {
	for i := range s.Rooms {
		if s.Rooms[i].Number == number {
			return &s.Rooms[i]
		}
	}
	return nil
}

// handleRooms handles GET /api/rooms and GET /api/rooms?available=true|false.
//
// BUG #6 (Two small bugs here):
// 1. `strconv.ParseBool` error is ignored with `_` — if someone calls `?available=maybe`,
//    return 400 Bad Request instead of silently treating it as false.
// 2. `var filtered []Room` starts as nil, which encodes as `null` in JSON instead of `[]`
//    when no rooms match (breaking the frontend). Initialize it as `[]Room{}`.
func (s *Store) handleRooms(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	availParam := r.URL.Query().Get("available")
	if availParam == "" {
		writeJSON(w, http.StatusOK, s.Rooms)
		return
	}

	wantAvail, _ := strconv.ParseBool(availParam)

	var filtered []Room
	for _, room := range s.Rooms {
		if room.Available == wantAvail {
			filtered = append(filtered, room)
		}
	}
	writeJSON(w, http.StatusOK, filtered)
}
