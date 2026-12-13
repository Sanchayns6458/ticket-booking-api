CREATE TABLE IF NOT EXISTS booking_items (
    id                UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    booking_id        UUID         NOT NULL REFERENCES bookings (id),
    ticket_tier_id    UUID         NOT NULL REFERENCES ticket_tiers (id),
    quantity          INTEGER      NOT NULL,
    unit_price_cents  INTEGER      NOT NULL,

    created_at        TIMESTAMPTZ  NOT NULL DEFAULT NOW(),

    CONSTRAINT booking_items_booking_tier_unique  UNIQUE (booking_id, ticket_tier_id),
    CONSTRAINT booking_items_quantity_positive    CHECK (quantity > 0),
    CONSTRAINT booking_items_price_positive       CHECK (unit_price_cents > 0)
);

CREATE INDEX IF NOT EXISTS idx_booking_items_ticket_tier_id ON booking_items (ticket_tier_id);
