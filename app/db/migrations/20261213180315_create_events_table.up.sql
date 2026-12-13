-- Events are the concerts users can book tickets for.
-- Ticket tiers (VIP, Front Row, GA) and their stock live in a separate table
-- that references events.id, so one event can have many tiers.

CREATE TABLE IF NOT EXISTS events (
    -- UUIDs can be generated anywhere (any region, any API instance) without
    -- coordinating a shared sequence, which suits a globally distributed setup.
    id          UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    name        VARCHAR(255) NOT NULL,
    description TEXT,
    -- URL of the event's cover image. Only the link is stored, not the image
    -- bytes: images belong in object storage (e.g. S3) behind a CDN.
    thumbnail   TEXT,
    venue       VARCHAR(255) NOT NULL,

    -- Store every instant as TIMESTAMPTZ (UTC internally). Users book from any
    -- country, so the client converts to the viewer's local time for display.
    starts_at   TIMESTAMPTZ  NOT NULL,
    ends_at     TIMESTAMPTZ,

    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),

    CONSTRAINT events_name_not_blank  CHECK (btrim(name) <> ''),
    CONSTRAINT events_venue_not_blank CHECK (btrim(venue) <> ''),
    CONSTRAINT events_ends_after_start CHECK (ends_at IS NULL OR ends_at > starts_at)
);

-- The catalog lists upcoming events ordered by start time.
CREATE INDEX IF NOT EXISTS idx_events_starts_at ON events (starts_at);
