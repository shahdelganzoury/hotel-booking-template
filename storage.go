package main

import (
	"encoding/json"
	"log"
	"os"
)

// Store holds all rooms and bookings in memory and saves them to disk.
//
// BUG #1 (JSON tag):
// `FilePath` has no `json:"-"` tag, so it gets saved inside data/store.json!
// Add `json:"-"` to keep it out of the JSON file.
type Store struct {
	FilePath string
	Rooms    []Room    `json:"rooms"`
	Bookings []Booking `json:"bookings"`
}

// NewStore creates a store with starter rooms and loads any saved data from disk.
func NewStore(filePath string) *Store {
	s := &Store{
		FilePath: filePath,
		Rooms:    defaultRooms(),
		Bookings: []Booking{},
	}
	if err := s.Load(); err != nil {
		log.Printf("warning: failed to load %s: %v", filePath, err)
	}
	return s
}

// Save writes rooms and bookings to s.FilePath as formatted JSON.
//
// BUG #2 (Missing folder):
// `os.WriteFile("data/store.json", ...)` will fail if the `data/` folder does not exist!
// Hint: call `os.MkdirAll(filepath.Dir(s.FilePath), 0755)` before `os.WriteFile`.
// Search: "golang os.MkdirAll filepath.Dir"
func (s *Store) Save() error {
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.FilePath, data, 0644)
}

// Load reads rooms and bookings from s.FilePath if the file exists.
func (s *Store) Load() error {
	data, err := os.ReadFile(s.FilePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil // first run: no saved file yet, keep defaultRooms()
		}
		return err
	}
	return json.Unmarshal(data, s)
}
