# Hotel Booking System

A complete Go standard-library hotel booking REST API with JSON file persistence (`data/store.json`) and a plain `static/index.html` frontend shell.

---

## 1. Quick Start

```bash
go run .
```

Open `http://localhost:8080` in your browser, or test the API with `curl`:

```bash
curl http://localhost:8080/api/health
curl http://localhost:8080/api/rooms
curl "http://localhost:8080/api/rooms?available=true"
```

---

## 2. API Endpoints

| Method | Path | Description | Status Codes |
|---|---|---|---|
| `GET` | `/api/health` | Health check (`{"status":"ok"}`) | `200`, `405` |
| `GET` | `/api/rooms` | List all rooms (optional `?available=true\|false`) | `200`, `400`, `405` |
| `POST` | `/api/bookings` | Create a booking and mark the room unavailable | `201`, `400`, `404`, `409`, `500` |
| `GET` | `/api/bookings/{id}` | Look up a booking by ID | `200`, `400`, `404`, `405` |
| `DELETE` | `/api/bookings/{id}` | Cancel a booking and free the room | `200`, `400`, `404`, `409`, `500` |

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

## 4. HTML & JS Cheat Sheet (Backend Connection)

You can prompt an AI to design the HTML layout and CSS in `static/index.html`. The 5 pieces that talk to Go:

1. **Element `id` attributes** (`id="rooms-preview"`) — how JS finds a spot on the page (`document.getElementById(...)`) to display API data.
2. **`fetch(url, options)`** — how the browser sends `GET`, `POST`, and `DELETE` requests to your Go routes.
3. **`JSON.stringify(...)` & `res.json()`** — turns JS objects into JSON for Go's `readJSON`, and parses Go's `writeJSON` response back into JS.
4. **`res.ok` & `data.error`** — `res.ok` is `false` on `400`/`404`/`409`/`500`; read `data.error` from your Go `writeError` and show it to the user.
5. **Same server (`localhost:8080`)** — `http.FileServer(http.Dir("static"))` serves `index.html` alongside `/api/...`, so no separate frontend server or CORS setup is needed.
