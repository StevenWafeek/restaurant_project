# Restaurant Backend API (Go + Gin + SQLite)

A RESTful backend API for a restaurant system built with **Go**, **Gin**, and **SQLite**.  
The project supports authentication using **JWT**, role-based authorization, and full CRUD operations for menus.

---

## 🚀 Features

- User authentication (Register & Login)
- JWT-based authorization
- Role-based access control (admin / staff)
# Restaurant Backend API (Go + Gin + SQLite)

A small RESTful backend for managing restaurant menus, built with Go, Gin, and SQLite. Includes JWT authentication, role-based authorization, and CRUD operations for menus.

---

## Features

- User signup & login
- JWT-based authentication
- Role-based authorization (`admin` vs `user`)
- Menu CRUD operations
- SQLite database (created automatically)

---

## Tech Stack

- Go
- Gin (HTTP framework)
- SQLite (via modernc.org/sqlite)
- bcrypt for password hashing
- golang-jwt for JWT tokens

---

## Project layout

`/` (repo root)
- `main.go` — app entrypoint
- `go.mod`
- `.gitignore`
- `README.md`
- `db/` — database init (`db.go`)
- `models/` — `user.go`, `menu.go`
- `routes/` — route handlers and middlewares
- `utils/` — `hash.go`, `jwt.go`
- `API-TEST/` — HTTP request examples

---

## Setup & run

1. Get dependencies:

```bash
go mod tidy
```

2. Run the server:

```bash
go run main.go
```

The server listens on `:3000` (http://localhost:3000).

## Next.js frontend

The `frontend/` directory contains the Next.js restaurant UI. See
`frontend/README.md` for local startup instructions. The frontend runs on port
3001 by default and connects to the Go API on port 3000.

Admin registration accepts the invitation code `NewAdminAdd`. You can also set
`ADMIN_SIGNUP_INVITE_CODE` in the backend environment to allow an additional
code. Because the default code is public and grants admin registration, replace
this behavior with a private invitation before deploying publicly. Public
`/signup` always creates a regular user; use `/admin/signup` with an invite code
to create an admin.

The menu starts with sample main and side dishes when its database is empty.
Admins can add an optional discount and upload dish photos (JPEG, PNG, WebP, or
GIF, up to 5 MB); uploaded images are stored in `./uploads`.

Windows PowerShell example to set a JWT secret for the current session before running (recommended in production to avoid hardcoding secrets):

```powershell
$env:JWT_SECRET = "your_secret_here"
go run main.go
```

Note: The repository currently uses a hardcoded JWT secret in `utils/jwt.go`. Move it to an environment variable for production.

Suggested `utils/jwt.go` change (example):

```go
import "os"

var jwtSecret = []byte(os.Getenv("JWT_SECRET"))
// consider fallback or failing fast if empty
```

---

## API Endpoints

- GET /health
- GET /menus
- GET /menus/:id
- POST /menus (requires `Authorization: Bearer <token>` and `role=admin`)
- PUT /menus/:id (admin)
- DELETE /menus/:id (admin)
- POST /uploads (admin; multipart field `image`)
- POST /signup
- POST /admin/signup
- POST /login
- GET /profile (customer account; includes points and order history)
- POST /orders (customer account; awards 10 points per paid order or redeems 50 points per meal)
- POST /guest-orders (anonymous order; no profile or rewards)

The customer shopping bag is saved in the browser. Customers can place a cash
order from the bag to earn 10 points, or redeem 50 points per meal. Guests can
also order without signing in and do not earn or redeem points. Admin accounts
do not have customer profiles or rewards.

Example signup/login JSON body:

```json
{
  "email": "admin@test.com",
  "password": "123456"
}
```

Login response:

```json
{
  "token": "JWT_TOKEN_HERE",
  "role": "admin"
}
```

Use the token in protected requests:

```bash
curl -H "Authorization: Bearer JWT_TOKEN_HERE" http://localhost:3000/menus
```

---

## Database

- The app creates `./api.db` automatically via `db.InitDB()` on startup.
- Add `api.db` to `.gitignore` (already recommended).

---

## Notes & recommendations

- Move `jwtSecret` out of source code into an environment variable before deploying.
- Consider adding refresh tokens and token expiration handling for better UX.
- Add unit and integration tests for handlers and models.
- Add Docker support for easier local deployment.

---

## Author

Steven — Full-Stack Developer

---

If you'd like, I can:

- Apply the `jwt` env var change to `utils/jwt.go` now
- Add a basic `Dockerfile` and `docker-compose.yml`
- Add example API calls in `API-TEST/` as `.http` files

Tell me which of the above you'd like next.

