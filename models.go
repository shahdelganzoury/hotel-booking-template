package main

// Room represents a single hotel room.
// Your team can add fields here if needed, as long as everyone agrees first.
type Room struct {
	Number    int    `json:"number"`
	Type      string `json:"type"`      // e.g. "Single", "Double", "Suite"
	Price     int    `json:"price"`     // price per night
	Available bool   `json:"available"` // true if the room can be booked
}

// Booking represents a guest reservation.
// Agreed-upon fields between backend and the AI-prompted frontend.
type Booking struct {
	ID         string `json:"id"`
	GuestName  string `json:"guest_name"`
	GuestEmail string `json:"guest_email"`
	RoomNumber int    `json:"room_number"`
	CheckIn    string `json:"check_in"`  // YYYY-MM-DD
	CheckOut   string `json:"check_out"` // YYYY-MM-DD
	TotalPrice int    `json:"total_price"`
	Status     string `json:"status"` // "confirmed" or "cancelled"
}

// ErrorResponse is the standard JSON shape for every API error.
type ErrorResponse struct {
	Error string `json:"error"`
}
