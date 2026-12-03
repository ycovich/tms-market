package model

import "errors"

type Line struct {
	ProductID int64
	Quantity  int
	Price     int64
}

type Reservation struct {
	ID    string
	Lines []Line
}

type Order struct {
	ID            int64
	CustomerID    int64
	Key           string
	RequestHash   string
	Status        string
	ReservationID string
	Total         int64
	Lines         []Line
}

var (
	ErrCustomerNotFound   = errors.New("customer not found")
	ErrInsufficientStock  = errors.New("insufficient stock")
	ErrRemoteUnavailable  = errors.New("remote service unavailable")
	ErrReservationExpired = errors.New("reservation expired")
)
