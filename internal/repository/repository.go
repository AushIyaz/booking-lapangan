package repository

import (
	"context"
	"errors"

	"github.com/AushIyaz/booking-lapangan/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) ListCourts(ctx context.Context) ([]domain.Court, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, name, type
		FROM courts
		ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	courts := make([]domain.Court, 0)
	for rows.Next() {
		var c domain.Court
		if err := rows.Scan(&c.ID, &c.Name, &c.Type); err != nil {
			return nil, err
		}
		courts = append(courts, c)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return courts, nil
}

func (r *Repository) GetBookingByID(ctx context.Context, id int64) (domain.Booking, error) {
	var b domain.Booking
	err := r.pool.QueryRow(ctx, `
		SELECT id, court_id, customer_name, booking_date::text, start_hour, created_at
		FROM bookings
		WHERE id = $1`, id,
	).Scan(&b.ID, &b.CourtID, &b.CustomerName, &b.BookingDate, &b.StartHour, &b.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Booking{}, domain.ErrBookingNotFound
		}
		return domain.Booking{}, err
	}
	return b, nil
}

func (r *Repository) CreateBooking(ctx context.Context, req domain.CreateBookingRequest) (domain.Booking, error) {
	var b domain.Booking
	err := r.pool.QueryRow(ctx, `
		INSERT INTO bookings (court_id, customer_name, booking_date, start_hour)
		VALUES ($1, $2, $3, $4)
		RETURNING id, court_id, customer_name, booking_date::text, start_hour, created_at`,
		req.CourtID, req.CustomerName, req.BookingDate, req.StartHour,
	).Scan(&b.ID, &b.CourtID, &b.CustomerName, &b.BookingDate, &b.StartHour, &b.CreatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			switch pgErr.Code {
			case "23505": // unique_violation: slot (court, tanggal, jam) sudah terisi
				return domain.Booking{}, domain.ErrSlotAlreadyBooked
			case "23503": // foreign_key_violation: court_id tidak ada di tabel courts
				return domain.Booking{}, domain.ErrCourtNotFound
			}
		}
		return domain.Booking{}, err
	}
	return b, nil
}