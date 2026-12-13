# Concurrency: race conditions and deadlocks

Two people must never get the same ticket, and a ticket must never be given back twice. This document explains how the booking API makes sure of that, and which tests prove it.

All protection lives in Postgres: row locks, a `WHERE` condition, a `CHECK` constraint and a `UNIQUE` index. Nothing depends on memory inside one API process, so the guarantees hold however many API instances run behind the load balancer.

## The four guards

| # | Guard | Where | Stops |
|---|---|---|---|
| 1 | Take stock in one conditional `UPDATE` | `bookings/repository.go` `takeStock` | Two buyers getting the last ticket |
| 2 | Lock tiers in one order | `bookings/service.go` `hold`, `bookings/validate.go` | Two bookings deadlocking |
| 3 | `UNIQUE (idempotency_key)` | bookings migration, `bookings/service.go` `Create` | A double click or retry booking twice |
| 4 | Only change `PENDING` bookings | `bookings/repository.go` `updateStatusQuery`, `ReleaseHold` | Tickets given back twice, or a paid booking expired |

### 1. Take stock in one conditional UPDATE

```sql
UPDATE ticket_tiers
SET available_quantity = available_quantity - $1, updated_at = NOW()
WHERE id = $2 AND available_quantity >= $1
RETURNING event_id, price_cents
```

The check (`available_quantity >= qty`) and the decrement are the same statement. Postgres locks the tier row while it updates it and keeps the lock until the transaction commits. A second buyer's `UPDATE` on the same row waits. When the first commits, Postgres (at the default `READ COMMITTED` level) re-evaluates the second buyer's `WHERE` against the new row. If the tickets ran out, it updates 0 rows, and the API answers `409 not enough tickets left`.

The naive version is a `SELECT` to check the stock followed by an `UPDATE` to take it. Two buyers can both pass the `SELECT` before either runs the `UPDATE`, and both get the ticket. The single statement has no such gap.

The table also has `CHECK (available_quantity >= 0 AND available_quantity <= total_quantity)`. If a future query forgets the `WHERE`, Postgres still refuses to oversell.

```mermaid
sequenceDiagram
    participant A as Buyer A
    participant R as VIP tier row (1 left)
    participant B as Buyer B
    A->>R: UPDATE ... WHERE available >= 1
    Note over R: locked by A, 1 → 0
    B->>R: same UPDATE
    Note over B: waits for A's lock
    A->>R: INSERT booking + items, COMMIT
    Note over R: lock released
    R-->>B: re-check: 0 >= 1 is false, 0 rows updated
    B->>R: ROLLBACK
    Note over A: 201 CONFIRMED
    Note over B: 409 not enough tickets left
```

### 2. Lock tiers in one order (deadlocks)

A booking can hold several tiers. If booking X locks VIP then GA, and booking Y locks GA then VIP, each waits for the other forever. Postgres detects that, kills one of them, and that request fails with an error.

To prevent it, the service sorts a booking's tiers by id before taking stock, so every transaction locks rows in the same order: the second one waits instead of deadlocking. Tier ids are first turned into lowercase standard UUIDs during validation. Otherwise `"B..."` would sort before `"a..."` in Go while Postgres orders them by value, and the order would differ.

Giving tickets back (`ReleaseHold`) locks the booking row first, then the tiers in the same ascending order, so it can't deadlock with a booking that is taking stock either.

### 3. Unique idempotency key

The client sends an `Idempotency-Key` header, a UUID made once per checkout. `bookings` has `UNIQUE (idempotency_key)`.

- A normal retry finds the existing booking before doing anything and returns it.
- Two copies arriving at the same moment can both pass that check. The second one blocks on the tier row (guard 1) until the first commits, then fails one of two ways:
  - its `INSERT` hits the unique key (Postgres error `23505`)
  - there's no stock left, because the first copy took it
- Either way its whole transaction rolls back, including the customer row it inserted, and the API returns the first copy's booking.
- A retry of a booking that `FAILED` or `EXPIRED` returns `409`, telling the client to use a new key. It never charges twice.

### 4. Only change PENDING bookings

After `COMMIT`, a booking is `PENDING` and holds its tickets for 10 minutes while the card is charged. Three things can move it on:

- the payment succeeds → `CONFIRMED`
- the payment fails → `FAILED` and the tickets go back on sale
- the expiry worker finds it past `expires_at` → `EXPIRED` and the tickets go back on sale

Every one of these updates says `WHERE status = 'PENDING'`. The first to run locks the booking row and changes it. Any other then updates 0 rows and does nothing, so tickets are never returned twice and a paid booking is never expired.

The card is charged **after** `COMMIT`, so a slow payment never holds a tier lock. If the server stops during payment, the booking stays `PENDING` and the expiry worker releases it after 10 minutes.

## The whole flow

```mermaid
flowchart TD
    A([POST /api/v1/bookings]) --> B[Validate, normalise ids]
    B -->|invalid| X1[422]
    B --> C{Key already used?}
    C -->|yes| X2[Return that booking: 200, or 409 if FAILED/EXPIRED]
    C -->|no| D["BEGIN, insert customer, sort tiers by id (guard 2)"]
    D --> E["UPDATE ticket_tiers ... WHERE available >= qty (guard 1, row lock)"]
    E --> F{Row updated?}
    F -->|no| X3[ROLLBACK, 409 sold out, or the other copy's booking]
    F -->|yes, every tier| G["INSERT booking PENDING + items (guard 3)"]
    G --> H{Duplicate key?}
    H -->|yes| X4[ROLLBACK, return the other copy's booking]
    H -->|no| I[COMMIT: locks released]
    I --> J[Charge card through the payment provider]
    J -->|declined / provider error| X5["FAILED WHERE PENDING, tickets back (guard 4): 402 / 502"]
    J -->|paid| K["CONFIRMED WHERE PENDING (guard 4)"]
    K --> L([201 CONFIRMED])
    W[Expiry worker, every minute] -.->|"EXPIRED WHERE PENDING (guard 4)"| K
```

## Tests

The tests run against a real Postgres test database with Go's race detector on (`-race`).

| Test | What it proves | Guard |
|---|---|---|
| `TestCreate_ConcurrentBuyersNeverOversell` | 50 buyers at once for 5 tickets: exactly 5 booked, 45 sold out, stock ends at 0 | 1 |
| `TestCreate_SameKeyConcurrentlyBooksOnce` | the same request 10 times at once: one booking, stock taken once | 3 |
| `TestCreate_SameKeyLastTicketReturnsBooking` | 5 copies racing for the last ticket all get the same booking | 1, 3 |
| `TestReleaseHold_OnlyOnce` | releasing a hold twice gives the tickets back once | 4 |
| `TestReleaseExpired` | the expiry job run twice releases once | 4 |
| `TestCreate_SameKeyAfterDeclineDoesNotChargeAgain` | retrying a declined booking does not charge again | 3 |
| `TestValidateCreateRequest` (different-case tier ids) | the same tier sent in two spellings is rejected before any lock is taken | 2 |

The concurrency tests pass 20 out of 20 runs with `-race -count=20`. Removing the `WHERE available_quantity >= $1` from guard 1 makes `TestCreate_ConcurrentBuyersNeverOversell` fail, so the test can catch the bug it is meant to catch.

No test yet runs two bookings that take the same tiers in opposite order (guard 2). It is protected by design, as described above.
