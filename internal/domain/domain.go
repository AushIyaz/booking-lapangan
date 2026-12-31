package domain

import (
	"errors"
	"time"
)

type Court struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
}

type Booking struct {
	ID           int64     `json:"id"`
	CourtID      int64     `json:"court_id"`
	CustomerName string    `json:"customer_name"`
	BookingDate  string    `json:"booking_date"`
	StartHour    int       `json:"start_hour"`
	CreatedAt    time.Time `json:"created_at"`
}

type CreateBookingRequest struct {
	CourtID      int64  `json:"court_id"`
	CustomerName string `json:"customer_name"`
	BookingDate  string `json:"booking_date"`
	StartHour    int    `json:"start_hour"`
}

var (
	ErrCourtNotFound     = errors.New("court not found")
	ErrBookingNotFound   = errors.New("booking not found")
	ErrSlotAlreadyBooked = errors.New("slot already booked")
	ErrInvalidInput      = errors.New("invalid input")
)