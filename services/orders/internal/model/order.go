package model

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
	Status        string
	ReservationID string
	Total         int64
	Lines         []Line
}
