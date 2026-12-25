package main

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
)

// Store holds all rooms and bookings in memory and saves them to disk.
type Store struct {
	FilePath string    `json:"-"`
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
func (s *Store) Save() error {
	if err := os.MkdirAll(filepath.Dir(s.FilePath), 0755); err != nil {
		return err
	}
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
			return nil
		}
		return err
	}
	return json.Unmarshal(data, s)
}
