package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"market/internal/customers"
	"market/internal/orders"
	"market/internal/products"

	"github.com/jackc/pgx/v5"
)

type Products interface {
	Create(ctx context.Context, product *products.Product) error
	ByID(ctx context.Context, productID int64) (products.Product, error)
}

type Customers interface {
	Create(ctx context.Context, customer *customers.Customer) error
}

type Orders interface {
	Create(ctx context.Context, customerID int64, lines []orders.Line) (orders.Order, error)
}

type Handler struct {
	products  Products
	customers Customers
	orders    Orders
}

func New(products Products, customers Customers, orders Orders) http.Handler {
	handler := &Handler{products: products, customers: customers, orders: orders}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /products", handler.createProduct)
	mux.HandleFunc("GET /products/{id}", handler.getProduct)
	mux.HandleFunc("POST /customers", handler.createCustomer)
	mux.HandleFunc("POST /orders", handler.createOrder)
	mux.HandleFunc("GET /healthz", func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(http.StatusOK)
	})

	return mux
}

type productRequest struct {
	Name  string `json:"name"`
	Price int64  `json:"price"`
	Stock int    `json:"stock"`
}

type customerRequest struct {
	Name string `json:"name"`
}

type orderRequest struct {
	CustomerID int64              `json:"customer_id"`
	Lines      []orderLineRequest `json:"lines"`
}

type orderLineRequest struct {
	ProductID int64 `json:"product_id"`
	Quantity  int   `json:"quantity"`
}

func (h *Handler) createProduct(writer http.ResponseWriter, request *http.Request) {
	var body productRequest
	if !decode(writer, request, &body) {
		return
	}
	product := products.Product{Name: body.Name, Price: body.Price, Stock: body.Stock}
	if err := h.products.Create(request.Context(), &product); err != nil {
		writeError(writer, err)
		return
	}

	writeJSON(writer, http.StatusCreated, product)
}

func (h *Handler) getProduct(writer http.ResponseWriter, request *http.Request) {
	id, err := strconv.ParseInt(request.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeErrorStatus(writer, http.StatusBadRequest, "invalid product id")
		return
	}

	product, err := h.products.ByID(request.Context(), id)
	if err != nil {
		writeError(writer, err)
		return
	}

	writeJSON(writer, http.StatusOK, product)
}

func (h *Handler) createCustomer(writer http.ResponseWriter, request *http.Request) {
	var body customerRequest
	if !decode(writer, request, &body) {
		return
	}
	if strings.TrimSpace(body.Name) == "" {
		writeErrorStatus(writer, http.StatusBadRequest, "invalid customer")
		return
	}

	customer := customers.Customer{Name: body.Name}
	if err := h.customers.Create(request.Context(), &customer); err != nil {
		writeError(writer, err)
		return
	}

	writeJSON(writer, http.StatusCreated, customer)
}

func (h *Handler) createOrder(writer http.ResponseWriter, request *http.Request) {
	var body orderRequest
	if !decode(writer, request, &body) {
		return
	}

	lines := make([]orders.Line, 0, len(body.Lines))
	for _, line := range body.Lines {
		lines = append(lines, orders.Line{ProductID: line.ProductID, Quantity: line.Quantity})
	}

	order, err := h.orders.Create(request.Context(), body.CustomerID, lines)
	if err != nil {
		writeError(writer, err)
		return
	}

	writeJSON(writer, http.StatusCreated, order)
}

func decode(writer http.ResponseWriter, request *http.Request, target any) bool {
	if request.Header.Get("Content-Type") != "application/json" {
		writeErrorStatus(writer, http.StatusUnsupportedMediaType, "content type must be application/json")
		return false
	}
	if err := json.NewDecoder(request.Body).Decode(target); err != nil {
		writeErrorStatus(writer, http.StatusBadRequest, "invalid JSON")
		return false
	}

	return true
}

func writeError(writer http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		writeErrorStatus(writer, http.StatusNotFound, "not found")
	case errors.Is(err, products.ErrInvalid), errors.Is(err, customers.ErrInvalid), errors.Is(err, orders.ErrInvalid):
		writeErrorStatus(writer, http.StatusBadRequest, "invalid request")
	case strings.Contains(err.Error(), "stock"):
		writeErrorStatus(writer, http.StatusConflict, "insufficient stock")
	default:
		writeErrorStatus(writer, http.StatusInternalServerError, "internal error")
	}
}

func writeJSON(writer http.ResponseWriter, status int, value any) {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(status)
	_ = json.NewEncoder(writer).Encode(value)
}

func writeErrorStatus(writer http.ResponseWriter, status int, message string) {
	writeJSON(writer, status, map[string]string{"error": message})
}
