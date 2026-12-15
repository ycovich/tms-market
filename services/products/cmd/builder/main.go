package main

import (
	"errors"
	"fmt"
)

// ReviewQuery describes which reviews to read. It contains settings only;
// it does not connect to a database or execute a query.
type ReviewQuery struct {
	ProductID int64
	Limit     int64
	Offset    int64
	Sort      string
	MinRating int
}

const defaultLimit int64 = 20
const defaultSort = "newest"

// NewReviewQuery is a regular constructor. It works well when the caller
// knows every setting and is happy to pass them together.
func NewReviewQuery(productID, limit, offset int64, sort string, minRating int) (ReviewQuery, error) {
	query := ReviewQuery{
		ProductID: productID,
		Limit:     limit,
		Offset:    offset,
		Sort:      sort,
		MinRating: minRating,
	}
	if err := query.Validate(); err != nil {
		return ReviewQuery{}, err
	}
	return query, nil
}

// Validate checks the rules that every finished query must satisfy.
func (q ReviewQuery) Validate() error {
	switch {
	case q.ProductID <= 0:
		return errors.New("productID must be positive")
	case q.Limit < 1 || q.Limit > 100:
		return errors.New("limit must be between 1 and 100")
	case q.Offset < 0:
		return errors.New("offset cannot be negative")
	case q.Sort != "newest" && q.Sort != "rating":
		return errors.New("sort must be newest or rating")
	case q.MinRating < 0 || q.MinRating > 5:
		return errors.New("minimum rating must be between 0 and 5")
	default:
		return nil
	}
}

// ReviewQueryOption changes one optional setting before validation.
type ReviewQueryOption func(*ReviewQuery)

func WithLimit(limit int64) ReviewQueryOption {
	return func(q *ReviewQuery) { q.Limit = limit }
}

func WithOffset(offset int64) ReviewQueryOption {
	return func(q *ReviewQuery) { q.Offset = offset }
}

func WithSort(sort string) ReviewQueryOption {
	return func(q *ReviewQuery) { q.Sort = sort }
}

func WithMinRating(rating int) ReviewQueryOption {
	return func(q *ReviewQuery) { q.MinRating = rating }
}

// NewReviewQueryWithOptions is useful when optional settings should have
// defaults and callers should name only the settings they want to change.
func NewReviewQueryWithOptions(productID int64, options ...ReviewQueryOption) (ReviewQuery, error) {
	query := ReviewQuery{
		ProductID: productID,
		Limit:     defaultLimit,
		Sort:      defaultSort,
	}
	for _, option := range options {
		option(&query)
	}
	if err := query.Validate(); err != nil {
		return ReviewQuery{}, err
	}
	return query, nil
}

// FindReviewsBuilder keeps intermediate settings separate from the finished
// ReviewQuery. Build is the only way to get the validated result.
type FindReviewsBuilder struct {
	query ReviewQuery
}

func NewFindReviewsBuilder(productID int64) *FindReviewsBuilder {
	return &FindReviewsBuilder{query: ReviewQuery{
		ProductID: productID,
		Limit:     defaultLimit,
		Sort:      defaultSort,
	}}
}

func (b *FindReviewsBuilder) Limit(limit int64) *FindReviewsBuilder {
	b.query.Limit = limit
	return b
}

func (b *FindReviewsBuilder) Offset(offset int64) *FindReviewsBuilder {
	b.query.Offset = offset
	return b
}

func (b *FindReviewsBuilder) SortBy(sort string) *FindReviewsBuilder {
	b.query.Sort = sort
	return b
}

func (b *FindReviewsBuilder) MinRating(rating int) *FindReviewsBuilder {
	b.query.MinRating = rating
	return b
}

func (b *FindReviewsBuilder) Build() (ReviewQuery, error) {
	if err := b.query.Validate(); err != nil {
		return ReviewQuery{}, err
	}
	return b.query, nil
}

func main() {
	regular, err := NewReviewQuery(42, 20, 40, "rating", 4)
	if err != nil {
		panic(err)
	}
	withOptions, err := NewReviewQueryWithOptions(42,
		WithOffset(40), WithSort("rating"), WithMinRating(4))
	if err != nil {
		panic(err)
	}
	built, err := NewFindReviewsBuilder(42).
		MinRating(4).
		SortBy("rating").
		Offset(40).
		Build()
	if err != nil {
		panic(err)
	}

	fmt.Printf("constructor:  %+v\n", regular)
	fmt.Printf("WithOptions:  %+v\n", withOptions)
	fmt.Printf("Builder:      %+v\n", built)
}
