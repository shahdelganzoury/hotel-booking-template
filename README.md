# Hotel Booking System — Starter Template

A minimal Go standard-library starter for the 4-person **Remote Hotel Booking System** project.

## Run it
```bash
go run .
```
Then open `http://localhost:8080` in your browser, or test the starter endpoints:
```bash
curl http://localhost:8080/api/health
curl http://localhost:8080/api/rooms
```

## Project Layout (by Role)
| File | Owner | What's here now |
|---|---|---|
| `models.go` | Whole team | Shared `Room`, `Booking`, and `ErrorResponse` structs |
| `rooms.go` | Room Management | Starter rooms + working `GET /api/rooms` example |
| `bookings.go` | Guest & Booking Management | Stubbed `/api/bookings` and `/api/bookings/{id}` routes |
| `validation.go` | Pricing & Validation | Working `writeJSON` and `writeError` helpers |
| `storage.go` | Persistence & Server | In-memory `Store` + `Load`/`Save` stubs |
| `main.go` | Persistence & Server | Server setup, routing, and `static/` file server |
| `static/index.html` | Whole team (AI-prompted) | Starter shell with a working `/api/health` and `/api/rooms` fetch |

## Read Before Coding (Team Check)
Before writing any new code, make sure everyone on the team can answer:
1. Why is `Store` passed as a pointer receiver (`func (s *Store) ...`) on the handlers?
2. What do `writeJSON` and `writeError` do, and why are they shared helpers?
3. Why are `/api/bookings` and `/api/bookings/` registered as two separate routes in `main.go`?
4. How does `static/index.html` get served without a separate frontend server?
5. What exact JSON fields will your team send and return for `POST /api/bookings`?
