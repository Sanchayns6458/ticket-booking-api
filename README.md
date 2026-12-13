# Ticket Booking API

The backend for a concert ticket booking app, written in Go. Customers browse events, see how many tickets are left in each tier (VIP $100, Front Row $50, General Admission $10), and book one or more tickets with a simulated card payment. Two people can never get the same ticket, even when they book at the same moment.

**How double-booking and deadlocks are prevented: [docs/concurrency.md](docs/concurrency.md).**

## Tech Stack

- **Go** 1.27.5 (module `github.com/Sanchayns6458/ticket-booking-api`), standard library `net/http` router, `database/sql` with **pgx** v5
- **PostgreSQL** 19, migrations with **golang-migrate**
- **Docker** and **Docker Compose** for local development, **[Air](https://github.com/air-verse/air)** for live reload

## Getting Started

### 1. Create your environment file

```bash
cp app/.env.example app/.env
```

Replace `<DB_PASSWORD>` in `DATABASE_URL` with the Postgres password: `DB_PASSWORD` if you set it, otherwise the default in `compose.yml`.

| Variable | Used by | Default | What it does |
|---|---|---|---|
| `PORT` | API | `8080` | Port the API listens on inside the container. Keep it `8080`; `compose.yml` maps to it. |
| `ENV` | API | `development` | `production` switches logs from debug to info level |
| `DATABASE_URL` | API, migrate, seed | required | Postgres connection string |
| `PAYMENT_PROVIDER` | API | `simulator` | Who charges cards. An unknown name stops the server at startup. |
| `APP_PORT` | Compose | `8080` | Port on your machine for the API |
| `DB_USER`, `DB_PASSWORD`, `DB_NAME`, `DB_EXTERNAL_PORT` | Compose | see `compose.yml` | Postgres container settings |

### 2. Start the containers

```bash
bash start-docker.sh --build     # first time
bash start-docker.sh             # later
```

This starts Postgres and the API. The API container runs `go mod tidy`, then Air, which rebuilds and restarts the server whenever a `.go` file changes.

### 3. Create the tables and sample data

```bash
docker exec ticket-booking-api make migrate-up
docker exec ticket-booking-api make db-seed
```

The seeder adds 10 concerts, each with VIP × 50, Front Row × 100 and GA × 500 tickets. It is safe to run more than once.

### 4. Try it

```bash
curl localhost:8080/api/v1/events
```

`bash app-cli.sh` opens a shell inside the API container. `bash start-docker.sh stop` stops everything (`--help` lists all actions).

## API

All responses have the same shape: `{"status": true, "message": "...", "data": ...}`, or `{"status": false, "message": "..."}` on error.

| Method | Path | What it does |
|---|---|---|
| `GET` | `/api/v1/healthz` | Health check |
| `GET` | `/api/v1/events` | All events, soonest first |
| `GET` | `/api/v1/events/{id}` | One event with every tier: price, total and available tickets. Sold-out tiers are included with `available_quantity: 0`. |
| `POST` | `/api/v1/bookings` | Book tickets and pay |
| `GET` | `/api/v1/bookings/{id}` | One booking with its items |

### Booking tickets

```bash
curl -X POST localhost:8080/api/v1/bookings \
  -H "Idempotency-Key: $(uuidgen)" \
  -H "Content-Type: application/json" \
  -d '{
    "customer": { "full_name": "Test User", "email": "test@example.com", "phone": "+977 9800000000", "country": "NP" },
    "items":    [ { "tier_id": "<tier id from GET /events/{id}>", "quantity": 2 } ],
    "payment":  { "card_number": "4242 4242 4242 4242", "exp_month": 12, "exp_year": 2030, "cvc": "123" }
  }'
```

- `Idempotency-Key` is a UUID the client makes once per checkout. Sending the same request again with the same key never books or charges twice.
- One booking holds 1 to 3 tiers of the same event, with 1 to 10 tickets per tier.
- Each booking saves the customer's details as a new customer row. There is no login.

| Response | When |
|---|---|
| `201` booking confirmed | Booked and paid |
| `200` booking already exists | Same key again, booking confirmed or still paying |
| `400` | Missing or invalid `Idempotency-Key`, or the body isn't valid JSON |
| `402` payment was declined: *reason* | The card was declined; the tickets go back on sale |
| `409` | Not enough tickets left, or a retry of a booking that failed (use a new key) |
| `422` | Invalid customer, tier, quantity or card |
| `502` | The payment provider failed; the tickets go back on sale |

### Simulated payments

No real payment provider is used. The `simulator` provider decides the result from the card number, like Stripe's test cards:

| Card number | Result |
|---|---|
| `4242 4242 4242 4242` | Paid |
| `4000 0000 0000 0002` | Declined: card declined |
| `4000 0000 0000 9995` | Declined: insufficient funds |
| `4000 0000 0000 0119` | Provider error (502) |
| Any other valid number | Paid |

Successful and declined payments get a Stripe-style payment id such as `pi_3MtwBwLkdIwHu7ix28a3tqPa`, saved on the booking with the provider name. Card details are never stored or logged.

To add a real provider, implement `payments.Provider` (`Name` and `Charge`) in a new file under `app/internal/modules/payments/`, add one `case` to `NewProvider`, and set `PAYMENT_PROVIDER`.

## Running the Tests

The tests that touch the database use a separate `ticket_booking_test` database, so your dev data is never changed. They are skipped when `TEST_DATABASE_URL` is not set.

Create and migrate the test database once:

```bash
docker exec ticket-booking-api-postgres-server-1 psql -U postgres -c "CREATE DATABASE ticket_booking_test"
docker exec ticket-booking-api sh -c 'DATABASE_URL=$(echo "$DATABASE_URL" | sed "s#/postgres?#/ticket_booking_test?#") go run ./cmd/migrate up'
```

Run every test with the race detector:

```bash
docker exec ticket-booking-api sh -c 'TEST_DATABASE_URL=$(echo "$DATABASE_URL" | sed "s#/postgres?#/ticket_booking_test?#") go test ./... -race -count=1'
```

## Project Structure

```
backend-api/
├── app/
│   ├── cmd/
│   │   ├── api/                 # API server entry point
│   │   ├── migrate/             # go run ./cmd/migrate up|down
│   │   └── seed/                # sample events and tiers
│   ├── db/
│   │   ├── migrations/          # SQL migrations
│   │   └── seeders/
│   ├── internal/
│   │   ├── config/              # environment variables
│   │   ├── database/            # Postgres connection pool
│   │   ├── logger/              # JSON logger (slog)
│   │   ├── response/            # shared JSON response shape
│   │   ├── server/              # HTTP server and timeouts
│   │   ├── testdb/              # test database helpers
│   │   └── modules/
│   │       ├── healthz/
│   │       ├── events/          # event catalog and tier stock
│   │       ├── bookings/        # booking flow, hold expiry
│   │       └── payments/        # card checks, providers, simulator
│   ├── Makefile
│   └── .env.example
├── docs/concurrency.md          # race conditions and deadlocks
├── compose.yml
├── start-docker.sh              # start, stop, restart, status, logs
└── app-cli.sh                   # shell inside the API container
```

Each module has the same files: `route.go` (routes), `handler.go` (HTTP), `repository.go` (SQL), `model.go` (types) and `messages.go` (every message shown to clients or written to logs).

## Data Model

| Table | Holds |
|---|---|
| `events` | Concerts: name, venue, start and end time (UTC) |
| `ticket_tiers` | VIP / FRONT_ROW / GA per event: price in cents, total and available tickets |
| `customers` | Name, email, phone and country from the booking form |
| `bookings` | One checkout: status (`booking_status` enum: `PENDING`, `CONFIRMED`, `FAILED`, `EXPIRED`), total, idempotency key, hold expiry, payment provider and payment id |
| `booking_items` | Tickets per tier in a booking, with the price paid |

Money is stored as integer US cents. All times are `TIMESTAMPTZ` in UTC; clients convert to local time.

## Decisions and Trade-offs

- **Stock is a counter per tier, not a row per seat.** Tiers are general admission within their section, so a counter is enough and a booking touches 1 to 3 rows instead of up to 30. Assigned seating would need a row per seat.
- **Locking lives in Postgres.** A conditional `UPDATE` under a row lock prevents overselling without application locks, Redis or `SERIALIZABLE` retries. Locks are held only for a few milliseconds, until `COMMIT`. See [docs/concurrency.md](docs/concurrency.md).
- **Payment runs after `COMMIT`.** A slow payment never holds a lock. The booking stays `PENDING` for up to 10 minutes; if the server stops mid-payment, the expiry worker puts the tickets back.
- **Idempotency key instead of login.** Retries are safe without accounts. Every booking stores its own customer row, so one email can appear on many rows.
- **One payment attempt per booking.** A declined card fails the booking and frees the tickets; the customer starts a new checkout. A separate pay step with retries would be closer to real checkouts but needs more API and UI.
- **Simulated payments.** The assignment rules out real providers. The `payments.Provider` interface keeps the swap to a real one to a new file and a setting.

## Availability and Scale

These describe the design intent; only the single-region setup runs locally.

- **99.99% availability.** API instances hold no state, so a load balancer can drop a failed one. Instances and a synchronous Postgres standby are spread across three availability zones, with automatic failover, so no confirmed booking is lost. A warm copy in a second region covers a full region outage.
- **~1M daily users, ~50,000 at once.** Most traffic is browsing. A CDN caches `GET /events` for a few seconds and a read replica serves the rest, so only bookings reach the primary. Bookings for different tiers or events lock different rows and never wait on each other.
- **Booking p95 under 500 ms.** A booking is a handful of indexed single-row statements; the simulated payment adds 50 to 200 ms. Users far from the primary region add one round trip, about 150 to 250 ms.
- **Trade-off: one write region.** Every booking goes to one primary, even for distant users. Writing in several regions would cut that latency but could sell the same last ticket twice; a correct count matters more.
