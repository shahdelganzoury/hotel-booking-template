package main

// Store holds all rooms and bookings in memory.
// Owner: Persistence & Server
//
// BUG / TODO (JSON Tag):
// Look at `FilePath` below — it has no `json:"-"` tag yet!
// When you marshal Store to JSON in Level 4, `FilePath` will be saved inside store.json
// unless you add `json:"-"` to exclude it.
type Store struct {
	FilePath string
	Rooms    []Room    `json:"rooms"`
	Bookings []Booking `json:"bookings"`
}

// NewStore creates a store with starter rooms.
//
// Level 4 TODO (Error Handling):
// Call `s.Load()` here so a server restart keeps saved data.
// - If the file does not exist yet (`os.IsNotExist(err)`), that's normal on first run: keep defaultRooms().
// - If the file DOES exist but has broken JSON, log the error so the bug isn't hidden silently.
func NewStore(filePath string) *Store {
	return &Store{
		FilePath: filePath,
		Rooms:    defaultRooms(),
		Bookings: []Booking{},
	}
}

// Save writes the current rooms and bookings to s.FilePath as JSON.
//
// Level 4 TODO:
// - Make sure the parent folder exists first: `os.MkdirAll(filepath.Dir(s.FilePath), 0755)`
//   (BUG to avoid: `os.WriteFile("data/store.json", ...)` fails if `data/` doesn't exist!)
// - Encode with `json.MarshalIndent(s, "", "  ")` from `encoding/json`
// - Write with `os.WriteFile(s.FilePath, data, 0644)` from `os`
// - Return any error to the caller instead of ignoring it.
// - Search: "golang json.MarshalIndent os.WriteFile"
func (s *Store) Save() error {
	return nil
}

// Load reads rooms and bookings from s.FilePath.
//
// Level 4 TODO:
// - Read the file with `os.ReadFile(s.FilePath)`
// - If `os.IsNotExist(err)`, return nil (first run, no saved file yet)
// - Decode with `json.Unmarshal(data, s)` and return any error
// - Search: "golang os.ReadFile json.Unmarshal"
func (s *Store) Load() error {
	return nil
}
