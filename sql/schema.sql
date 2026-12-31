-- Jalankan dengan psql, contoh:
-- psql "$env:DATABASE_URL" -f sql/schema.sql
-- atau: psql -d booking_lapangan -f sql/schema.sql

CREATE TABLE IF NOT EXISTS courts (
    id   BIGSERIAL PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    type TEXT NOT NULL
);

-- UNIQUE (court_id, booking_date, start_hour) adalah kunci anti
-- double-booking di level database: satu lapangan hanya boleh
-- dibooking satu kali pada tanggal dan jam mulai yang sama.
CREATE TABLE IF NOT EXISTS bookings (
    id            BIGSERIAL PRIMARY KEY,
    court_id      BIGINT NOT NULL REFERENCES courts(id),
    customer_name TEXT NOT NULL,
    booking_date  DATE NOT NULL,
    start_hour    INT NOT NULL CHECK (start_hour BETWEEN 0 AND 23),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT bookings_court_date_hour_unique
        UNIQUE (court_id, booking_date, start_hour)
);
