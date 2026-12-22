package main

// Store holds all rooms and bookings in memory.
// Owner: Persistence & Server
type Store struct {
	FilePath string
	Rooms    []Room    `json:"rooms"`
	Bookings []Booking `json:"bookings"`
}

// NewStore creates a store with starter rooms.
// Level 4 TODO: try loading existing data from filePath first;
// only use defaultRooms() if the file does not exist yet.
func NewStore(filePath string) *Store {
	return &Store{
		FilePath: filePath,
		Rooms:    defaultRooms(),
		Bookings: []Booking{},
	}
}

// Save writes the current rooms and bookings to s.FilePath as JSON.
// Level 4 TODO: implement JSON persistence using encoding/json and os.WriteFile.
func (s *Store) Save() error {
	return nil
}

// Load reads rooms and bookings from s.FilePath.
// Level 4 TODO: implement loading using os.ReadFile and json.Unmarshal.
func (s *Store) Load() error {
	return nil
}
