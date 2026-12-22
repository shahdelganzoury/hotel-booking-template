# Hotel Booking System — Starter Template

A minimal Go standard-library starter for the 4-person **Remote Hotel Booking System** piscine project.

---

## 1. Project Objectives (Read This First)

You just learned Go — you are **not** expected to already know HTML or CSS. Here is what this project is actually teaching you:

1. **Build a real Go REST API from scratch (100% hand-written by your team).**
   Every backend endpoint, validation rule, error response, and JSON file save is written in plain Go using only the standard library.
2. **Design and agree on a JSON contract as a team.**
   Before coding, all 4 teammates agree on the exact URLs, HTTP methods, and JSON field names. That contract is what lets 4 people build in parallel without breaking each other's code.
3. **Use AI intentionally for the frontend design — while understanding how it talks to your backend.**
   This starter's `static/index.html` is intentionally plain. **You are encouraged to prompt an AI to design and style the UI** so the look and layout are your team's own work. However, you still must understand the small JavaScript/HTML pieces that connect the page to your Go server (see Section 5 below).

---

## 2. Quick Start

```bash
go run .
```

Then open `http://localhost:8080` in your browser, or test the working starter endpoints with `curl`:

```bash
curl http://localhost:8080/api/health
curl http://localhost:8080/api/rooms
```

---

## 3. How the App Flows (Request → Go → Response)

Every feature you build follows the same 6-step loop:

```text
Browser (static/index.html)
   │  1. JavaScript calls fetch("/api/...", { method, headers, body })
   ▼
main.go (http.ServeMux)
   │  2. Matches the URL path and calls the right handler function
   ▼
rooms.go / bookings.go (Handler)
   │  3. Checks r.Method (GET / POST / DELETE) and reads URL params or JSON body
   ▼
validation.go (Pricing & Validation)
   │  4. Validates input, calculates nights * price, checks error cases
   ▼
storage.go (Store)
   │  5. Reads/updates s.Rooms and s.Bookings, then saves to data/store.json
   ▼
writeJSON / writeError → Browser
      6. Sends HTTP status code + JSON back; JS reads it and updates the page
```

---

## 4. Files, Roles & All TODOs (With Hints)

Everything lives in `package main`, split by role so each teammate owns their own file:

| File | Owner | Already Working | What You Need to Build |
|---|---|---|---|
| `models.go` | Whole team | `Room`, `Booking`, `ErrorResponse` structs | Agree on any extra fields before coding |
| `main.go` | Persistence & Server | `handleHealth`, server setup, `./static` file server | Register `/api/rooms/` for single-room lookup |
| `rooms.go` | Room Management | `defaultRooms()`, `GET /api/rooms` | Filter `?available=true`, `GET /api/rooms/{number}`, `findRoom` |
| `bookings.go` | Guest & Booking | Stubbed `/api/bookings` & `/api/bookings/{id}` (`501`) | `POST /api/bookings`, `GET /api/bookings/{id}`, `DELETE /api/bookings/{id}` |
| `validation.go` | Pricing & Validation | `writeJSON`, `writeError` | JSON decode error handling, date parsing, nights × price, input checks |
| `storage.go` | Persistence & Server | In-memory `Store` struct | `Load()` and `Save()` to `data/store.json` |
| `static/index.html` | Whole team (AI-prompted) | Plain shell + working `/api/health` & `/api/rooms` fetch | Replace each section with your AI-prompted UI & styling |

### Detailed TODOs & What to Search For

#### Level 1 — Rooms API (`rooms.go`, `main.go`)
- Expand `defaultRooms()` with more rooms, types, and prices.
- In `handleRooms`, support `GET /api/rooms?available=true` (and `false`).
  - **Use:** `r.URL.Query().Get("available")`, `strconv.ParseBool`
  - **Search:** `"golang net/http query parameters"`, `"golang strconv.ParseBool"`
- Add `handleRoomByNumber` for `GET /api/rooms/{number}` and register `"/api/rooms/"` in `main.go`.
  - **Use:** `strings.TrimPrefix(r.URL.Path, "/api/rooms/")`, `strconv.Atoi`
  - **Search:** `"golang strings.TrimPrefix"`, `"golang strconv.Atoi"`
- Add a `findRoom(number int) *Room` helper returning `&s.Rooms[i]` so other handlers can update `room.Available` in place.

#### Level 2 — Bookings & Validation (`bookings.go`, `validation.go`)
- Implement `POST /api/bookings`: decode JSON body, validate inputs, compute `TotalPrice`, mark room unavailable, generate a booking ID, save, and return `201 Created`.
  - **Use:** `json.NewDecoder(r.Body).Decode(&req)`, `fmt.Sprintf("BK-%03d", ...)`
  - **Search:** `"golang json.NewDecoder r.Body"`, `"golang http.StatusCreated"`
- Implement date parsing and nights calculation in `validation.go`.
  - **Use:** `time.Parse("2006-01-02", ...)`, `out.After(in)`, `out.Sub(in).Hours() / 24`, `strings.TrimSpace`
  - **Search:** `"golang time.Parse YYYY-MM-DD"`, `"golang time.Sub days"`
- Implement `GET /api/bookings/{id}` to return a booking or `404 Not Found`.

#### Level 3 — Cancellation & Error Handling (`bookings.go`, `validation.go`, `rooms.go`)
- Implement `DELETE /api/bookings/{id}`: reject missing (`404`) or already-cancelled (`409 Conflict`) bookings, set `Status = "cancelled"`, free the room (`Available = true`), and save.
- **Starter Bugs & Error Cases You Must Handle:**
  1. `validation.go` (`writeJSON`): currently ignores the error from `json.NewEncoder(w).Encode(data)` with `_ =`. Log it instead.
  2. `bookings.go`: broken JSON body, empty body, or wrong field types (e.g. `"room_number": "abc"`) from `json.NewDecoder(r.Body).Decode(...)` must return `400 Bad Request` — never ignore `err` or crash.
  3. `rooms.go`: invalid query value like `?available=maybe` or non-numeric room ID like `/api/rooms/abc` must return `400 Bad Request`.
  4. `rooms.go`: initialize filtered slices with `[]Room{}` instead of `var filtered []Room` (a `nil` slice encodes as `null` in JSON instead of `[]`, breaking the frontend).
  5. `rooms.go` / `bookings.go`: modifying a loop variable from `for _, room := range s.Rooms` edits a **copy** — use an index (`&s.Rooms[i]`) to modify the real room.
  6. `storage.go`: `Store.FilePath` is missing a `json:"-"` tag (so it would leak into `store.json`), and `os.WriteFile("data/store.json", ...)` fails if the `data/` folder doesn't exist yet.

#### Level 4 — Persistence (`storage.go`)
- Implement `Save()` using `os.MkdirAll(filepath.Dir(s.FilePath), 0755)`, `json.MarshalIndent(s, "", "  ")`, and `os.WriteFile`.
- Implement `Load()` using `os.ReadFile`, `os.IsNotExist(err)` (normal on first run), and `json.Unmarshal`.
- Call `s.Load()` in `NewStore` and log any real load error (like corrupted JSON) instead of failing silently.
  - **Search:** `"golang os.ReadFile os.WriteFile json"`, `"golang os.IsNotExist"`

---

## 5. HTML & JS Cheat Sheet (What You Need to Understand for Backend Integration)

You can prompt an AI to write all the HTML layout and CSS styling. You only need to understand the **5 small pieces** in `static/index.html` that talk to your Go server:

1. **Element `id` attributes** (`<span id="server-status">`, `<section id="rooms-section">`)
   - Think of an `id` like a variable name for a spot on the page. JavaScript finds it with `document.getElementById("rooms-preview")` and puts your API data there.
2. **`fetch(url, options)`** — how the browser calls your Go API:
   - `GET`: `fetch("/api/rooms")` (reads data)
   - `POST`: `fetch("/api/bookings", { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({...}) })` (sends JSON to Go)
   - `DELETE`: `fetch("/api/bookings/" + id, { method: "DELETE" })` (cancels a booking)
3. **`JSON.stringify(...)` and `res.json()`**
   - `JSON.stringify(obj)` turns a JS object into JSON text for your Go `json.NewDecoder` to read.
   - `res.json()` parses the JSON your Go `writeJSON` / `writeError` sent back.
4. **Checking `res.ok` / `res.status`**
   - `res.ok` is `true` for 2xx responses (`200`, `201`) and `false` for errors (`400`, `404`, `405`, `409`, `500`).
   - When `res.ok` is `false`, read `data.error` (from your Go `writeError`) and show it on the page!
5. **No separate frontend server needed**
   - `mux.Handle("/", http.FileServer(http.Dir("static")))` in `main.go` serves `static/index.html` on the exact same `localhost:8080` as your API, so `fetch("/api/rooms")` works with zero CORS issues.

---

## 6. Read Before Coding (Team Check)

Before writing any new code, make sure everyone on the team can answer:
1. Why is `Store` passed as a pointer receiver (`func (s *Store) ...`) on the handlers?
2. What do `writeJSON` and `writeError` do, and why are they shared helpers?
3. Why are `/api/bookings` and `/api/bookings/` registered as two separate routes in `main.go`?
4. In `static/index.html`, how does `fetch("/api/rooms")` connect to `handleRooms` in `rooms.go`?
5. What exact JSON fields will your team send and return for `POST /api/bookings`?
