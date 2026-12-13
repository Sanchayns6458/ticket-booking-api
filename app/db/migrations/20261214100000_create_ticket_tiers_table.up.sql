CREATE TABLE IF NOT EXISTS ticket_tiers (
    id                  UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    event_id            UUID         NOT NULL REFERENCES events (id),
    name                VARCHAR(20)  NOT NULL,
    price_cents         INTEGER      NOT NULL,
    total_quantity      INTEGER      NOT NULL,
    available_quantity  INTEGER      NOT NULL,

    created_at          TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ  NOT NULL DEFAULT NOW(),

    CONSTRAINT ticket_tiers_event_name_unique   UNIQUE (event_id, name),
    CONSTRAINT ticket_tiers_name_valid          CHECK (name IN ('VIP', 'FRONT_ROW', 'GA')),
    CONSTRAINT ticket_tiers_price_positive      CHECK (price_cents > 0),
    CONSTRAINT ticket_tiers_total_positive      CHECK (total_quantity > 0),
    CONSTRAINT ticket_tiers_available_in_range  CHECK (available_quantity >= 0 AND available_quantity <= total_quantity)
);
