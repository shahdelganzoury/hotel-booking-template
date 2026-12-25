package main

import (
	"log"
	"net/http"
)

// handleHealth handles GET /api/health.
// Used to verify the server is running and by the frontend status badge.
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
	mux.HandleFunc("/api/bookings", store.handleBookings)
	mux.HandleFunc("/api/bookings/", store.handleBookingByID)

	// Serve the frontend from ./static on the same localhost:8080 server.
	mux.Handle("/", http.FileServer(http.Dir("static")))

<<<<<<< HEAD
	addr := ":8082"
=======
	addr := ":8080"
	_ = mux
>>>>>>> ff2d147cb9897096cd5e4d1c5ea0c079f2691594
	log.Printf("Hotel Booking Server running at http://localhost%s", addr)
}
