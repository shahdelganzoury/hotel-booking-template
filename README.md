# Hotel Booking System — Starter Template (4-Hour Edition)

A minimal Go standard-library starter designed so **1 Go pisciner can finish the entire project in under 4 hours** (or a team of 4 even faster).

---

## 1. Project Objectives (Read This First)

You just learned Go — you are **not** expected to already know HTML or CSS. Here is what you're practicing:

1. **Read and understand an existing Go HTTP codebase** (`net/http`, `encoding/json`, structs, pointers).
2. **Fix real starter bugs and build the core REST API endpoints** (filtering, booking creation, lookup, cancellation, validation, and error handling).
3. **Use AI for the frontend design while understanding how it talks to your Go server.**
   `static/index.html` is intentionally plain. **You are encouraged to prompt an AI to design and style the UI**, as long as you understand the 5 small HTML/JS pieces that connect to your Go backend (Section 5).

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
| **0:00 – 0:30** | Read the files, run the server, and answer the 5 check questions (Section 6). |
| **0:30 – 1:00** | Fix **BUG #1–#3** (`storage.go`, `validation.go`) and finish **TODO #1–#3** (`validation.go`, `rooms.go`). |
| **1:00 – 2:15** | Build **TODO #4–#6** in `bookings.go` (`POST /api/bookings`, `GET` & `DELETE /api/bookings/{id}`) and test with `curl`. |
| **2:15 – 3:45** | Prompt an AI to design `static/index.html` against your live API and iterate until every button and error message works. |
| **3:45 – 4:00** | Full test: book a room, look it up, cancel it, restart `go run .`, and confirm `data/store.json` kept your data. |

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

## 4. What's Already Built vs. Your Bugs & TODOs

**Already built for you** (read and understand how they work):
- `main.go` — `handleHealth`, all route wiring, and `./static` file server
- `models.go` — `Room`, `Booking`, `BookingRequest`, `ErrorResponse`
- `rooms.go` — 5 starter rooms, `findRoom(number)` pointer helper, `GET /api/rooms`
- `bookings.go` — `findBooking(id)` pointer helper
- `validation.go` — `writeJSON`, `writeError`, `readJSON`, date parsing skeleton
- `storage.go` — `Load()` and `Save()` JSON persistence

### 3 Starter Bugs to Fix
1. **`storage.go` — `BUG #1`:** Add `json:"-"` to `Store.FilePath` so it doesn't get written into `data/store.json`.
2. **`storage.go` — `BUG #2`:** In `Save()`, create the parent directory before `os.WriteFile` using `os.MkdirAll(filepath.Dir(s.FilePath), 0755)`.
3. **`validation.go` — `BUG #3`:** In `writeJSON`, stop ignoring `Encode`'s error with `_ =` — log it with `log.Printf`.

### 6 Focused TODOs (With Hints & Search Terms)
1. **`validation.go` — `TODO #1` (`calculateNights`):** Reject `check_out <= check_in` using `out.After(in)`.
   - *Search:* `"golang time.Time After"`
2. **`validation.go` — `TODO #2` (`validateBooking`):** Reject empty `GuestName` with `strings.TrimSpace(req.GuestName) == ""`.
   - *Search:* `"golang strings.TrimSpace"`
3. **`rooms.go` — `TODO #3` (`handleRooms`):** Filter rooms by `?available=true` or `false` (`r.URL.Query().Get("available")`, `strconv.ParseBool`). Return `400` on invalid values, and initialize `filtered := []Room{}` (not `nil`).
   - *Search:* `"golang r.URL.Query().Get"`, `"golang strconv.ParseBool"`
4. **`bookings.go` — `TODO #4` (`POST /api/bookings`):** Decode with `readJSON` (`400` on error), validate with `validateBooking` (`400`), check room (`404` / `409`), generate ID with `fmt.Sprintf("BK-%03d", len(s.Bookings)+1)`, set `room.Available = false`, call `s.Save()` (`500` on error), return `201 Created`.
   - *Search:* `"golang http.StatusCreated"`, `"golang json.NewDecoder error"`
5. **`bookings.go` — `TODO #5` (`GET /api/bookings/{id}`):** Extract ID with `strings.TrimPrefix(r.URL.Path, "/api/bookings/")` (`400` if empty, `404` if missing), return `200 OK`.
   - *Search:* `"golang strings.TrimPrefix"`
6. **`bookings.go` — `TODO #6` (`DELETE /api/bookings/{id}`):** Return `409 Conflict` if already cancelled, otherwise set `Status = "cancelled"`, free the room (`room.Available = true`), call `s.Save()`, and return `200 OK`.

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
