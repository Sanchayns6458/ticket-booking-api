CREATE TYPE booking_status AS ENUM ('PENDING', 'CONFIRMED', 'FAILED', 'EXPIRED');

CREATE TABLE IF NOT EXISTS bookings (
    id               UUID            PRIMARY KEY DEFAULT gen_random_uuid(),
    event_id         UUID            NOT NULL REFERENCES events (id),
    customer_id      UUID            NOT NULL REFERENCES customers (id),
    status           booking_status  NOT NULL DEFAULT 'PENDING',
    total_cents      INTEGER         NOT NULL,
    idempotency_key  VARCHAR(100)    NOT NULL,
    expires_at       TIMESTAMPTZ     NOT NULL,
    payment_provider VARCHAR(30),
    payment_id       VARCHAR(100),

    created_at       TIMESTAMPTZ     NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ     NOT NULL DEFAULT NOW(),

    CONSTRAINT bookings_idempotency_key_unique  UNIQUE (idempotency_key),
    CONSTRAINT bookings_payment_id_unique       UNIQUE (payment_id),
    CONSTRAINT bookings_total_positive          CHECK (total_cents > 0)
);

CREATE INDEX IF NOT EXISTS idx_bookings_event_id ON bookings (event_id);
CREATE INDEX IF NOT EXISTS idx_bookings_customer_id ON bookings (customer_id);
CREATE INDEX IF NOT EXISTS idx_bookings_pending_expires_at ON bookings (expires_at) WHERE status = 'PENDING';
