package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/AushIyaz/booking-lapangan/internal/domain"
	"github.com/AushIyaz/booking-lapangan/internal/repository"
)

type Service struct {
	repo *repository.Repository
}

func New(repo *repository.Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) ListCourts(ctx context.Context) ([]domain.Court, error) {
	return s.repo.ListCourts(ctx)
}

func (s *Service) CreateBooking(ctx context.Context, req domain.CreateBookingRequest) (domain.Booking, error) {
	if req.CourtID <= 0 {
		return domain.Booking{}, fmt.Errorf("%w: court_id must be greater than 0", domain.ErrInvalidInput)
	}

	req.CustomerName = strings.TrimSpace(req.CustomerName)
	if req.CustomerName == "" {
		return domain.Booking{}, fmt.Errorf("%w: customer_name must not be empty", domain.ErrInvalidInput)
	}

	parsed, err := time.Parse("2006-01-02", req.BookingDate)
	if err != nil || parsed.Format("2006-01-02") != req.BookingDate {
		return domain.Booking{}, fmt.Errorf("%w: booking_date must be a valid date in YYYY-MM-DD format", domain.ErrInvalidInput)
	}

	if req.StartHour < 0 || req.StartHour > 23 {
		return domain.Booking{}, fmt.Errorf("%w: start_hour must be between 0 and 23", domain.ErrInvalidInput)
	}

	return s.repo.CreateBooking(ctx, req)
}

func (s *Service) GetBookingByID(ctx context.Context, id int64) (domain.Booking, error) {
	if id <= 0 {
		return domain.Booking{}, fmt.Errorf("%w: id must be greater than 0", domain.ErrInvalidInput)
	}
	return s.repo.GetBookingByID(ctx, id)
}

