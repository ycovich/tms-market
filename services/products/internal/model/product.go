package model

import (
	"errors"
	"time"
)

var (
	ErrInsufficientStock  = errors.New("insufficient stock")
	ErrReservationExpired = errors.New("reservation expired")
)

type Product struct {
	ID    int64
	Name  string
	Price int64
	Stock int
}

type Sale struct {
	ProductID  int64
	Quantity   int
	Price      int64
	StockAfter int
}

type ReservationLine struct {
	ProductID int64
	Quantity  int
	Price     int64
}

type Reservation struct {
	ID          string
	Key         string
	RequestHash string
	ExpiresAt   time.Time
	Status      string
	Lines       []ReservationLine
}
