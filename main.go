package main

import (
	"log"
	"net/http"
)

// Owner: Persistence & Server

func main() {
	store := NewStore("data/store.json")

	mux := http.NewServeMux()

	// Health check endpoint (useful for testing and the Admin/Status screen).
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	// API routes
	mux.HandleFunc("/api/rooms", store.handleRooms)
	mux.HandleFunc("/api/bookings", store.handleBookings)
	mux.HandleFunc("/api/bookings/", store.handleBookingByID)

	// Serve the AI-prompted frontend from the ./static folder.
	mux.Handle("/", http.FileServer(http.Dir("static")))

	addr := ":8080"
	log.Printf("Hotel Booking Server running at http://localhost%s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
