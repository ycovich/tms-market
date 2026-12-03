package model

type Line struct {
	ProductID int64
	Quantity  int
	Price     int64
}
type Order struct {
	ID         int64
	CustomerID int64
	Key        string
	Total      int64
	Lines      []Line
}
