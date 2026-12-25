# Hotel Booking System — Starter Template (4-Hour Bug-Fix Edition)

A Go standard-library hotel booking API with **9 small bugs** planted in the backend and a plain `static/index.html` starter. Designed so **1 Go pisciner can finish in under 4 hours**.

---

## 1. Project Objectives (Read This First)

You just learned Go — you are **not** expected to write HTTP handlers from scratch or already know HTML/CSS. Here is what you're practicing:

1. **Read and understand an existing Go REST API** (`net/http`, `encoding/json`, structs, pointers, file I/O).
2. **Diagnose and fix 9 small backend bugs** (1–4 lines each — no writing full functions from scratch).
3. **Prompt an AI to design and style the frontend (`static/index.html`)** while understanding the 5 small HTML/JS pieces that connect to your Go backend (Section 5).

---

## 2. Quick Start & 4-Hour Pacing Plan

```bash
go run .
```
Once you fix the first bug, open `http://localhost:8080`, or test with `curl`:
```bash
curl http://localhost:8080/api/health
curl http://localhost:8080/api/rooms
```

| Time | What to do |
|---|---|
| **0:00 – 0:30** | Read the Go files, try `go run .`, and answer the 5 check questions (Section 6). |
| **0:30 – 1:45** | Hunt down and fix all **9 bugs** listed in Section 4, testing each behavior with `curl`. |
| **1:45 – 3:30** | Prompt an AI to design `static/index.html` (rooms list, booking form, lookup/cancel, error display) and iterate against your live API. |
| **3:30 – 4:00** | Full test: book a room, try booking it again, cancel it, restart `go run .`, and verify `data/store.json` kept your data. |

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

## 4. What's Broken (9 Bugs to Find & Fix)

Every endpoint is already written, but the API has **9 small bugs**. Test each symptom and fix it in the matching file:

1. **`main.go`:** Running `go run .` prints the startup message and exits immediately instead of actually serving HTTP requests on `:8080`. *(Package to check: `net/http`)*
2. **`storage.go`:** When `data/store.json` is saved, an internal field that shouldn't be stored in JSON leaks into the file. *(Topic to search: Go JSON struct tags)*
3. **`storage.go`:** Saving fails if the `data/` folder does not exist yet. *(Packages to check: `os`, `path/filepath`)*
4. **`validation.go`:** `writeJSON` silently ignores errors if encoding the JSON response fails. *(Package to check: `log`)*
5. **`validation.go`:** Booking with a check-out date on or before the check-in date is accepted and produces 0 or negative total price. *(Package to check: `time`)*
6. **`validation.go`:** Booking with an empty or whitespace-only guest name is accepted. *(Package to check: `strings`)*
7. **`rooms.go`:** Two issues in `handleRooms` — passing an invalid filter like `?available=maybe` doesn't return `400 Bad Request`, and an empty filter result returns `null` instead of `[]` in JSON. *(Package to check: `strconv`, Go empty slices vs `nil`)*
8. **`bookings.go`:** Two issues in `POST /api/bookings` — sending empty or malformed JSON doesn't return `400 Bad Request`, and booking an already-unavailable room succeeds instead of returning `409 Conflict`. *(Package to check: `encoding/json`, `net/http` status codes)*
9. **`bookings.go`:** Two issues in `DELETE /api/bookings/{id}` — cancelling an already-cancelled booking succeeds instead of returning `409 Conflict`, and cancelling a booking doesn't make the room available again.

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
