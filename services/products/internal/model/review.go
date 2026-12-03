package model

import "time"

type Review struct {
	ID        string
	ProductID int64
	Author    string
	Rating    int
	Comment   string
	CreatedAt time.Time
}
