package main

import (
	"log"
	"net/http"
)

// Owner: Persistence & Server

// handleHealth handles GET /api/health.
// Used to verify the server is running and by the Admin/Status screen.
func handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func main() {
	store := NewStore("data/store.json")

	mux := http.NewServeMux()

	// API routes — every route points to a named handler function.
	mux.HandleFunc("/api/health", handleHealth)
	mux.HandleFunc("/api/rooms", store.handleRooms)
	// Level 1 TODO (Room Management): register "/api/rooms/" for single-room lookup (e.g. GET /api/rooms/101).
	mux.HandleFunc("/api/bookings", store.handleBookings)
	mux.HandleFunc("/api/bookings/", store.handleBookingByID)

	// Serve the frontend from ./static so the browser can open http://localhost:8080
	// without running a separate frontend server.
	mux.Handle("/", http.FileServer(http.Dir("static")))

	addr := ":8080"
	log.Printf("Hotel Booking Server running at http://localhost%s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
