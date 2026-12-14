package transport

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"time"

	customersv1 "market/contracts/gen/customers/v1"
	ordersv1 "market/contracts/gen/orders/v1"
	productsv1 "market/contracts/gen/products/v1"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	streamErrorTrailer = "X-Stream-Error"
	maxJSONBodyBytes   = 1 << 20
)

type Customers interface {
	Create(context.Context, string) (*customersv1.Customer, error)
	ByID(context.Context, int64) (*customersv1.Customer, error)
}
type Products interface {
	Create(context.Context, string, int64, int32) (*productsv1.Product, error)
	ByID(context.Context, int64) (*productsv1.Product, error)
	AddReview(context.Context, *productsv1.AddReviewRequest) (*productsv1.Review, error)
	Reviews(context.Context, int64, int32, int64) ([]*productsv1.Review, int64, error)
	StreamReviews(context.Context, int64, func(*productsv1.Review) error) error
}
type Orders interface {
	Create(context.Context, *ordersv1.CreateOrderRequest) (*ordersv1.Order, error)
	ByID(context.Context, int64) (*ordersv1.Order, error)
}
type Handler struct {
	customers Customers
	products  Products
	orders    Orders
	ready     func(context.Context) error
}

func New(customers Customers, products Products, orders Orders, ready func(context.Context) error) http.Handler {
	h := &Handler{customers: customers, products: products, orders: orders, ready: ready}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	mux.HandleFunc("GET /readyz", h.readiness)
	mux.HandleFunc("POST /customers", h.createCustomer)
	mux.HandleFunc("GET /customers/{id}", h.customer)
	mux.HandleFunc("POST /products", h.createProduct)
	mux.HandleFunc("GET /products/{id}", h.product)
	mux.HandleFunc("POST /products/{id}/reviews", h.addReview)
	mux.HandleFunc("GET /products/{id}/reviews", h.reviews)
	mux.HandleFunc("GET /products/{id}/reviews/stream", h.streamReviews)
	mux.HandleFunc("POST /orders", h.createOrder)
	mux.HandleFunc("GET /orders/{id}", h.order)
	return mux
}

type customerRequest struct {
	Name string `json:"name"`
}
type productRequest struct {
	Name  string `json:"name"`
	Price int64  `json:"price"`
	Stock int32  `json:"stock"`
}
type reviewRequest struct {
	Author  string `json:"author"`
	Rating  int32  `json:"rating"`
	Comment string `json:"comment"`
}
type orderRequest struct {
	CustomerID int64                 `json:"customer_id"`
	Key        string                `json:"idempotency_key"`
	Lines      []*ordersv1.OrderLine `json:"lines"`
}

func (h *Handler) createCustomer(w http.ResponseWriter, r *http.Request) {
	var body customerRequest
	if !decode(w, r, &body) {
		return
	}
	value, err := h.customers.Create(r.Context(), body.Name)
	writeResult(w, http.StatusCreated, value, err)
}
func (h *Handler) customer(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	value, err := h.customers.ByID(r.Context(), id)
	writeResult(w, http.StatusOK, value, err)
}
func (h *Handler) createProduct(w http.ResponseWriter, r *http.Request) {
	var body productRequest
	if !decode(w, r, &body) {
		return
	}
	value, err := h.products.Create(r.Context(), body.Name, body.Price, body.Stock)
	writeResult(w, http.StatusCreated, value, err)
}
func (h *Handler) product(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	value, err := h.products.ByID(r.Context(), id)
	writeResult(w, http.StatusOK, value, err)
}
func (h *Handler) addReview(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var body reviewRequest
	if !decode(w, r, &body) {
		return
	}
	value, err := h.products.AddReview(r.Context(), &productsv1.AddReviewRequest{ProductId: id, Author: body.Author, Rating: body.Rating, Comment: body.Comment})
	writeResult(w, http.StatusCreated, value, err)
}
func (h *Handler) reviews(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	query := r.URL.Query()
	limit := int64(20)
	if raw := query.Get("limit"); raw != "" {
		parsed, err := strconv.ParseInt(raw, 10, 32)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid limit"})
			return
		}
		if parsed != 0 {
			limit = parsed
		}
	}
	var offset int64
	if raw := query.Get("offset"); raw != "" {
		parsed, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid offset"})
			return
		}
		offset = parsed
	}

	value, total, err := h.products.Reviews(r.Context(), id, int32(limit), offset)
	writeResult(w, http.StatusOK, map[string]any{"reviews": value, "total": total}, err)
}
func (h *Handler) streamReviews(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if _, ok = w.(http.Flusher); !ok {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "streaming is unavailable"})
		return
	}

	encoder := json.NewEncoder(w)
	controller := http.NewResponseController(w)
	if err := setStreamWriteDeadline(controller, time.Time{}); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "streaming is unavailable"})
		return
	}
	started := false
	start := func() {
		w.Header().Set("Content-Type", "application/x-ndjson")
		w.Header().Set("Trailer", streamErrorTrailer)
		w.WriteHeader(http.StatusOK)
		started = true
	}
	err := h.products.StreamReviews(r.Context(), id, func(review *productsv1.Review) error {
		if err := setStreamWriteDeadline(controller, time.Now().Add(15*time.Second)); err != nil {
			return err
		}
		if !started {
			start()
		}
		if err := encoder.Encode(review); err != nil {
			return err
		}
		flushErr := controller.Flush()
		clearErr := setStreamWriteDeadline(controller, time.Time{})
		if flushErr != nil {
			return flushErr
		}
		return clearErr
	})
	if err != nil {
		if !started {
			if deadlineErr := setStreamWriteDeadline(controller, time.Now().Add(15*time.Second)); deadlineErr != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "streaming is unavailable"})
				return
			}
			writeResult(w, http.StatusOK, nil, err)
			return
		}
		_ = setStreamWriteDeadline(controller, time.Now().Add(15*time.Second))
		w.Header().Set(streamErrorTrailer, status.Code(err).String())
		return
	}
	if !started {
		if err = setStreamWriteDeadline(controller, time.Now().Add(15*time.Second)); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "streaming is unavailable"})
			return
		}
		start()
		return
	}
	_ = setStreamWriteDeadline(controller, time.Now().Add(15*time.Second))
}
func setStreamWriteDeadline(controller *http.ResponseController, deadline time.Time) error {
	err := controller.SetWriteDeadline(deadline)
	if errors.Is(err, http.ErrNotSupported) {
		return nil
	}
	return err
}
func (h *Handler) createOrder(w http.ResponseWriter, r *http.Request) {
	var body orderRequest
	if !decode(w, r, &body) {
		return
	}
	value, err := h.orders.Create(r.Context(), &ordersv1.CreateOrderRequest{CustomerId: body.CustomerID, IdempotencyKey: body.Key, Lines: body.Lines})
	writeResult(w, http.StatusCreated, value, err)
}
func (h *Handler) order(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	value, err := h.orders.ByID(r.Context(), id)
	writeResult(w, http.StatusOK, value, err)
}
func decode(w http.ResponseWriter, r *http.Request, target any) bool {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxJSONBodyBytes))
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		writeJSON(w, http.StatusRequestEntityTooLarge, map[string]string{"error": "request body too large"})
		return false
	}
	if err != nil || bytes.Equal(bytes.TrimSpace(body), []byte("null")) || json.Unmarshal(body, target) != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "expected a single JSON object"})
		return false
	}
	return true
}
func pathID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return 0, false
	}
	return id, true
}
func writeResult(w http.ResponseWriter, success int, value any, err error) {
	if err == nil {
		writeJSON(w, success, value)
		return
	}
	code := http.StatusInternalServerError
	switch status.Code(err) {
	case codes.InvalidArgument:
		code = http.StatusBadRequest
	case codes.NotFound:
		code = http.StatusNotFound
	case codes.FailedPrecondition:
		code = http.StatusConflict
	case codes.AlreadyExists:
		code = http.StatusConflict
	case codes.Unavailable:
		code = http.StatusServiceUnavailable
	}
	writeJSON(w, code, map[string]string{"error": status.Convert(err).Message()})
}
func writeJSON(w http.ResponseWriter, code int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(value)
}

func (h *Handler) readiness(w http.ResponseWriter, r *http.Request) {
	if h.ready != nil {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := h.ready(ctx); err != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "not ready"})
			return
		}
	}
	w.WriteHeader(http.StatusOK)
}
