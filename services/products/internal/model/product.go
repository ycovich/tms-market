package model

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
