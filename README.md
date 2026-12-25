# Hotel Booking System — Starter Template (4-Hour Bug-Fix Edition)

A complete, working Go standard-library hotel booking API with **8 small, realistic bugs planted in the backend** and a plain `static/index.html` starter. Designed so **1 Go pisciner can finish in under 4 hours**.

---

## 1. Project Objectives (Read This First)

You just learned Go — you are **not** expected to write HTTP handlers from scratch or already know HTML/CSS. Here is what you're practicing:

1. **Read and understand an existing Go REST API** (`net/http`, `encoding/json`, structs, pointers, file I/O).
2. **Find and fix 8 small, real-world backend bugs** (1–4 lines each — no writing full functions from scratch!).
3. **Prompt an AI to design and style the frontend (`static/index.html`)** while understanding the 5 small HTML/JS pieces that connect to your Go backend (Section 5).

---

## 2. Quick Start & 4-Hour Pacing Plan

```bash
go run .
```
Open `http://localhost:8080`, or test with `curl`:
```bash
curl http://localhost:8080/api/health
curl http://localhost:8080/api/rooms
```

| Time | What to do |
|---|---|
| **0:00 – 0:30** | Read the Go files, run `go run .`, and answer the 5 check questions (Section 6). |
| **0:30 – 1:45** | Fix **BUG #1 – BUG #8** across `storage.go`, `validation.go`, `rooms.go`, and `bookings.go`, testing each fix with `curl`. |
| **1:45 – 3:30** | Prompt an AI to design `static/index.html` (rooms list, booking form, lookup/cancel, error display) and iterate against your live API. |
| **3:30 – 4:00** | End-to-end test: book a room, try booking it again, cancel it, restart `go run .`, and verify `data/store.json` kept your data. |

---

## 3. How the App Flows (Request → Go → Response)

```text
Browser (static/index.html)
   │  1. JavaScript calls fetch("/api/...", { method, headers, body })
   ▼
main.go (http.ServeMux)
   │  2. Matches the URL path and calls the named handler function
   ▼
rooms.go / bookings.go (Handler)
   │  3. Checks r.Method, reads query/path params or calls readJSON(r, &req)
   ▼
validation.go (Validation & Pricing)
   │  4. Validates guest name + dates and calculates nights * room.Price
   ▼
storage.go (Store)
   │  5. Updates s.Rooms / s.Bookings and saves to data/store.json
   ▼
writeJSON / writeError → Browser
      6. Sends HTTP status code + JSON back; JS updates the page
```

---

## 4. The 8 Simple Bugs to Fix (With Hints & Search Terms)

Every endpoint is already written — you only need to fix these 8 small bugs:

1. **`storage.go` — `BUG #1` (JSON tag):** Add `` `json:"-"` `` to `Store.FilePath` so it doesn't leak into `data/store.json`.
   - *Search:* `"golang json struct tag omit field"`
2. **`storage.go` — `BUG #2` (Missing folder):** In `Save()`, create the parent directory before `os.WriteFile` using `os.MkdirAll(filepath.Dir(s.FilePath), 0755)`.
   - *Search:* `"golang os.MkdirAll filepath.Dir"`
3. **`validation.go` — `BUG #3` (Ignored encode error):** In `writeJSON`, check the error from `json.NewEncoder(w).Encode(data)` and log it with `log.Printf` instead of `_ =`.
   - *Search:* `"golang log.Printf error"`
4. **`validation.go` — `BUG #4` (Date order):** In `calculateNights`, reject `check_out <= check_in` using `!out.After(in)`.
   - *Search:* `"golang time.Time After"`
5. **`validation.go` — `BUG #5` (Empty guest name):** In `validateBooking`, reject blank names using `strings.TrimSpace(req.GuestName) == ""`.
   - *Search:* `"golang strings.TrimSpace"`
6. **`rooms.go` — `BUG #6` (Bad query param & `null` JSON):** In `handleRooms`, return `400 Bad Request` if `strconv.ParseBool` fails (e.g. `?available=maybe`), and change `var filtered []Room` to `filtered := []Room{}` so empty results return `[]` instead of `null`.
   - *Search:* `"golang strconv.ParseBool"`, `"golang empty slice json null"`
7. **`bookings.go` — `BUG #7` (Decoder error & double-booking):** In `handleBookings`, handle the error from `readJSON(r, &req)` (`400 Bad Request`) instead of `_ =`, and reject unavailable rooms (`!room.Available`) with `409 Conflict` (`http.StatusConflict`).
   - *Search:* `"golang json.NewDecoder error"`, `"golang http.StatusConflict"`
8. **`bookings.go` — `BUG #8` (Cancel edge cases):** In `handleBookingByID` (`DELETE`), reject already-cancelled bookings (`booking.Status == "cancelled"`) with `409 Conflict`, and free the room (`room.Available = true`) using `s.findRoom(booking.RoomNumber)` before calling `s.Save()`.

---

## 5. HTML & JS Cheat Sheet (Backend Connection)

You can prompt an AI to design the entire HTML layout and CSS. You only need to understand the **5 small pieces** in `static/index.html` that talk to Go:

1. **Element `id` attributes** (`id="rooms-preview"`) — how JS finds a spot on the page (`document.getElementById(...)`) to display API data.
2. **`fetch(url, options)`** — how the browser sends `GET`, `POST`, and `DELETE` requests to your Go routes.
3. **`JSON.stringify(...)` & `res.json()`** — turns JS objects into JSON for Go's `readJSON`, and parses Go's `writeJSON` response back into JS.
4. **`res.ok` & `data.error`** — `res.ok` is `false` on `400`/`404`/`409`/`500`; read `data.error` from your Go `writeError` and show it to the user.
5. **Same server (`localhost:8080`)** — `http.FileServer(http.Dir("static"))` serves `index.html` alongside `/api/...`, so no separate frontend server or CORS setup is needed.

---

## 6. Read Before Coding (5-Minute Check)

1. Why do `findRoom` and `findBooking` return `*Room` / `*Booking` instead of values?
2. What do `writeJSON`, `writeError`, and `readJSON` do?
3. Why are `/api/bookings` and `/api/bookings/` two separate routes in `main.go`?
4. In `static/index.html`, how does `fetch("/api/rooms")` reach `handleRooms` in `rooms.go`?
5. What happens when `go run .` starts and `data/store.json` does not exist yet?
