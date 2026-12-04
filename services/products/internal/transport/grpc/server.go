package grpc

import (
	"context"
	"errors"

	productsv1 "market/contracts/gen/products/v1"
	"market/services/products/internal/model"
	"market/services/products/internal/service"

	"github.com/jackc/pgx/v5"
	googlegrpc "google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Products interface {
	Create(context.Context, string, int64, int) (model.Product, error)
	ByID(context.Context, int64) (model.Product, error)
	Sell(context.Context, int64, int) (model.Sale, error)
	AddReview(context.Context, int64, string, int, string) (model.Review, error)
	Reviews(context.Context, int64, int, int64) ([]model.Review, int64, error)
	StreamReviews(context.Context, int64, func(model.Review) error) error
	Reserve(context.Context, string, []model.ReservationLine) (model.Reservation, error)
	Confirm(context.Context, string) error
	Release(context.Context, string) error
}
type Server struct {
	productsv1.UnimplementedProductServiceServer
	products Products
}

func New(products Products) *Server { return &Server{products: products} }
func (s *Server) CreateProduct(ctx context.Context, r *productsv1.CreateProductRequest) (*productsv1.CreateProductResponse, error) {
	p, e := s.products.Create(ctx, r.GetName(), r.GetPrice(), int(r.GetStock()))
	if e != nil {
		return nil, mapError(e)
	}
	return &productsv1.CreateProductResponse{Product: productResponse(p)}, nil
}
func (s *Server) GetProduct(ctx context.Context, r *productsv1.GetProductRequest) (*productsv1.GetProductResponse, error) {
	p, e := s.products.ByID(ctx, r.GetProductId())
	if e != nil {
		return nil, mapError(e)
	}
	return &productsv1.GetProductResponse{Product: productResponse(p)}, nil
}
func (s *Server) SellProduct(ctx context.Context, r *productsv1.SellProductRequest) (*productsv1.SellProductResponse, error) {
	sale, e := s.products.Sell(ctx, r.GetProductId(), int(r.GetQuantity()))
	if e != nil {
		return nil, mapError(e)
	}
	return &productsv1.SellProductResponse{ProductId: sale.ProductID, Quantity: int32(sale.Quantity), Price: sale.Price, StockAfter: int32(sale.StockAfter)}, nil
}
func (s *Server) AddReview(ctx context.Context, r *productsv1.AddReviewRequest) (*productsv1.AddReviewResponse, error) {
	review, e := s.products.AddReview(ctx, r.GetProductId(), r.GetAuthor(), int(r.GetRating()), r.GetComment())
	if e != nil {
		return nil, mapError(e)
	}
	return &productsv1.AddReviewResponse{Review: reviewResponse(review)}, nil
}
func (s *Server) ListReviews(ctx context.Context, r *productsv1.ListReviewsRequest) (*productsv1.ListReviewsResponse, error) {
	reviews, total, e := s.products.Reviews(ctx, r.GetProductId(), int(r.GetLimit()), r.GetOffset())
	if e != nil {
		return nil, mapError(e)
	}
	response := &productsv1.ListReviewsResponse{Total: total}
	for _, review := range reviews {
		response.Reviews = append(response.Reviews, reviewResponse(review))
	}
	return response, nil
}
func (s *Server) StreamReviews(r *productsv1.StreamReviewsRequest, stream googlegrpc.ServerStreamingServer[productsv1.Review]) error {
	err := s.products.StreamReviews(stream.Context(), r.GetProductId(), func(review model.Review) error {
		return stream.Send(reviewResponse(review))
	})
	if err != nil {
		return mapError(err)
	}
	return nil
}
func productResponse(p model.Product) *productsv1.Product {
	return &productsv1.Product{Id: p.ID, Name: p.Name, Price: p.Price, Stock: int32(p.Stock)}
}
func reviewResponse(r model.Review) *productsv1.Review {
	return &productsv1.Review{Id: r.ID, ProductId: r.ProductID, Author: r.Author, Rating: int32(r.Rating), Comment: r.Comment, CreatedAt: r.CreatedAt.Format("2006-01-02T15:04:05Z07:00")}
}
func mapError(err error) error {
	if code := status.Code(err); code != codes.Unknown {
		return err
	}
	switch {
	case errors.Is(err, context.Canceled):
		return status.Error(codes.Canceled, err.Error())
	case errors.Is(err, context.DeadlineExceeded):
		return status.Error(codes.DeadlineExceeded, err.Error())
	case errors.Is(err, service.ErrInvalid):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, service.ErrConflict):
		return status.Error(codes.AlreadyExists, err.Error())
	case errors.Is(err, model.ErrInsufficientStock), errors.Is(err, model.ErrReservationExpired):
		return status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, pgx.ErrNoRows):
		return status.Error(codes.NotFound, "not found")
	default:
		return status.Error(codes.Internal, "internal error")
	}
}

func (s *Server) ReserveStock(ctx context.Context, request *productsv1.ReserveStockRequest) (*productsv1.ReserveStockResponse, error) {
	lines := make([]model.ReservationLine, 0, len(request.GetLines()))
	for _, line := range request.GetLines() {
		lines = append(lines, model.ReservationLine{ProductID: line.GetProductId(), Quantity: int(line.GetQuantity())})
	}
	reservation, err := s.products.Reserve(ctx, request.GetIdempotencyKey(), lines)
	if err != nil {
		return nil, mapError(err)
	}
	return &productsv1.ReserveStockResponse{Reservation: reservationResponse(reservation)}, nil
}

func (s *Server) ConfirmReservation(ctx context.Context, request *productsv1.ConfirmReservationRequest) (*productsv1.ConfirmReservationResponse, error) {
	if err := s.products.Confirm(ctx, request.GetReservationId()); err != nil {
		return nil, mapError(err)
	}
	return &productsv1.ConfirmReservationResponse{}, nil
}

func (s *Server) ReleaseReservation(ctx context.Context, request *productsv1.ReleaseReservationRequest) (*productsv1.ReleaseReservationResponse, error) {
	if err := s.products.Release(ctx, request.GetReservationId()); err != nil {
		return nil, mapError(err)
	}
	return &productsv1.ReleaseReservationResponse{}, nil
}

func reservationResponse(reservation model.Reservation) *productsv1.Reservation {
	response := &productsv1.Reservation{Id: reservation.ID}
	for _, line := range reservation.Lines {
		response.Lines = append(response.Lines, &productsv1.ReservationLine{
			ProductId: line.ProductID,
			Quantity:  int32(line.Quantity),
			Price:     line.Price,
		})
	}
	return response
}
