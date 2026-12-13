CREATE TABLE IF NOT EXISTS customers (
    id          UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    full_name   VARCHAR(255) NOT NULL,
    email       VARCHAR(255) NOT NULL,
    phone       VARCHAR(30),
    country     CHAR(2),

    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),

    CONSTRAINT customers_full_name_not_blank CHECK (btrim(full_name) <> ''),
    CONSTRAINT customers_email_not_blank     CHECK (btrim(email) <> ''),
    CONSTRAINT customers_country_iso_code    CHECK (country IS NULL OR country ~ '^[A-Z]{2}$')
);

CREATE INDEX IF NOT EXISTS idx_customers_email ON customers (email);
