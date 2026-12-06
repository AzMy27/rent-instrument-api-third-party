# Music Instrument Rental REST API

A Clean Architecture RESTful API for a music instrument rental service built with **Go**, **Echo**, **PostgreSQL**, and **GORM**, featuring role-based access control (`customer` & `admin`), multi-instrument band rentals, **Xendit Invoice Sandbox** payment gateway integration, return condition & damage inspection, Swagger documentation, and isolated handler unit tests.

---

## Key Features

- **Authentication & Role-Based Access Control (RBAC)**: User registration (`bcrypt`) and JWT login embedding user `role`, enforced by `AuthMiddleware` and `AdminOnly` middleware.
- **Instrument Catalog & Repair Tracking**: Public catalog browsing (`GET /instruments`, `GET /instruments/:id`) and Admin-only CRUD plus repair stock restoration (`POST /instruments/:id/repair` moving units from `damaged_stock` back to available `stock`).
- **Multi-Instrument Rental Checkout**: Book multiple instruments in a single rental (`rentals` + `rental_items`) inside an atomic GORM transaction (`db.Transaction`), supporting two payment methods:
  - `deposit`: instant deduction from user `deposit_amount` (`booked`).
  - `xendit`: creates a Xendit Invoice URL (`pending_payment`) and confirms booking/stock upon `GET /payments/:external_id` verification.
- **Deposit Top-Up via Xendit**: Generate Xendit Sandbox invoices (`POST /top-up`) and verify payment status (`GET /top-up/:external_id`) to credit user `deposit_amount`.
- **Return & Damage Inspection (Admin)**: Admin inspects returned rental items (`"good"` or `"damaged"`), records `damaged_fee`, updates `damaged_stock`, and restores `"good"` units to rentable `stock`.
- **Booking History**: View user rental history with preloaded items, instrument details, and payment status (`GET /booking-report`).
- **Centralized Error Handling & Logging**: Sentinel domain errors mapped consistently via `NewHTTPErrorHandler` with `Logrus` request logging.
- **API Documentation & Unit Tests**: Integrated Swagger UI (`/swagger/*`) and isolated HTTP handler tests (`testify/mock` + `httptest`).

---

## Tech Stack

- **Language**: Go (`1.27.1`)
- **Web Framework**: [Echo v4](https://github.com/labstack/echo) (`github.com/labstack/echo/v4`)
- **Database & ORM**: PostgreSQL + [GORM](https://gorm.io/) (`gorm.io/gorm`, `gorm.io/driver/postgres`)
- **Authentication & Security**: [golang-jwt/jwt/v5](https://github.com/golang-jwt/jwt), `golang.org/x/crypto/bcrypt`
- **Payment Gateway**: [Xendit Invoice API v2](https://developers.xendit.co/) (`https://api.xendit.co/v2/invoices`)
- **API Docs & Logging**: [Swaggo (`echo-swagger`)](https://github.com/swaggo/echo-swagger), [Logrus](https://github.com/sirupsen/logrus)
- **Testing**: [Testify](https://github.com/stretchr/testify) (`assert`, `mock`) & `net/http/httptest`

---

## Project Architecture

```text
.
├── cmd/
│   └── main.go                       # Application entrypoint, DI wiring, public/auth/admin routes
├── config/
│   └── database.go                   # PostgreSQL GORM initialization (DB_DSN)
├── data/
│   └── data.sql                      # PostgreSQL DDL & seed data (roles: customer, admin)
├── docs/                             # Generated Swagger documentation
├── internal/
│   ├── client/
│   │   └── xendit.go                 # Xendit Invoice API v2 HTTP client
│   ├── domain/
│   │   └── contract.go               # Repository, Client, and Usecase interfaces
│   ├── handler/
│   │   ├── instrument_handler.go     # Instrument CRUD + Repair handlers
│   │   ├── instrument_handler_test.go
│   │   ├── payment_handler.go        # Rental Xendit payment verification handler
│   │   ├── rental_handler.go         # Multi-item rental checkout, return, and report handlers
│   │   ├── rental_handler_test.go
│   │   ├── topup_handler.go          # Deposit top-up handlers
│   │   ├── topup_handler_test.go
│   │   ├── user_handler.go           # Auth & profile handlers
│   │   └── user_handler_test.go
│   ├── middleware/
│   │   └── middleware.go             # LogrusLogger, AuthMiddleware, AdminOnly, NewHTTPErrorHandler
│   ├── model/
│   │   ├── errors.go                 # Sentinel errors
│   │   ├── entity/                   # GORM models (Role, User, Instrument, Rental, RentalItem, Topup, Payment)
│   │   └── http/                     # Request & response DTOs
│   ├── repository/                   # GORM queries & atomic transactions
│   └── usecase/                      # Business logic & validation
└── go.mod                            # Go module (project-rental-alat-musik)
```

---

## Database Schema

Defined in [`data/data.sql`](./data/data.sql):

- `roles` — Role definitions (seeded with `1 = customer`, `2 = admin`)
- `users` — Accounts, `deposit_amount`, and `role_id`
- `instruments` — Music instruments, rentable `stock`, `damaged_stock`, `cost`, and `condition`
- `rentals` — Rental headers (`user_id`, `total_cost`, `status`, `rental_at`, `return_at`)
- `rental_items` — Per-instrument line items (`quantity`, `rental_days`, `subtotal`, `return_condition`, `damaged_fee`)
- `topups` — Xendit deposit top-up records (`external_id`, `payment_url`, `status`)
- `payments` — Rental payment records (`deposit` / `xendit`, `external_id`, `payment_url`, `status`)

---

## Getting Started

### Prerequisites

- Go (`1.27.1` in `go.mod`)
- PostgreSQL
- Xendit Sandbox account (`XENDIT_SECRET_KEY`)

### 1. Database Setup

Create a PostgreSQL database and apply [`data/data.sql`](./data/data.sql):

```bash
psql -U postgres -d your_db_name -f data/data.sql
```

### 2. Environment Variables

Create a `.env` file in the project root (excluded from Git via `.gitignore`):

```env
DB_DSN=postgres://postgres:password@localhost:5432/your_db_name?sslmode=disable
JWT_SECRET=your_super_secret_key
XENDIT_SECRET_KEY=your_xendit_sandbox_secret_key
PORT=8080
```

> `PORT` is optional and defaults to `8080`.

### 3. Run the Server

```bash
go mod tidy
go run cmd/main.go
```

Swagger UI is available at `http://localhost:8080/swagger/index.html`.

---

## Running Unit Tests

Handler tests run without requiring live PostgreSQL or Xendit connections by mocking the usecase layer (`testify/mock` + `httptest`):

```bash
go test -v ./...
```

---

## API Endpoints

### Public Endpoints

| Method | Endpoint | Description |
| :--- | :--- | :--- |
| `POST` | `/register` | Register a new customer account |
| `POST` | `/login` | Authenticate user and receive JWT token |
| `GET` | `/instruments` | List all music instruments |
| `GET` | `/instruments/:id` | Get instrument detail by ID |

### Protected Endpoints (`Authorization: Bearer <token>`)

| Method | Endpoint | Description |
| :--- | :--- | :--- |
| `GET` | `/profile` | Get user profile, role, and current deposit balance |
| `POST` | `/top-up` | Create a Xendit deposit top-up invoice |
| `GET` | `/top-up/:external_id` | Verify Xendit top-up status and credit deposit when paid |
| `POST` | `/rent-products` | Rent one or more instruments via `deposit` or `xendit` |
| `GET` | `/payments/:external_id` | Verify Xendit rental payment status and confirm booking |
| `GET` | `/booking-report` | List authenticated user's rental history with items and payment details |

### Admin-Only Endpoints (`Authorization: Bearer <token>`, Role: `admin`)

| Method | Endpoint | Description |
| :--- | :--- | :--- |
| `POST` | `/instruments` | Add a new instrument |
| `PUT` | `/instruments/:id` | Update an existing instrument |
| `DELETE` | `/instruments/:id` | Delete an instrument |
| `POST` | `/instruments/:id/repair` | Move repaired units from `damaged_stock` back to available `stock` |
| `POST` | `/rentals/:id/return` | Process rental return, record item conditions (`good`/`damaged`) & damage fees |
