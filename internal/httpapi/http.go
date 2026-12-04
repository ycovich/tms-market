package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"market/internal/model"
	"market/internal/service"

	"github.com/jackc/pgx/v5"
)

type Products interface {
	CreateProduct(ctx context.Context, product *model.Product) error
	ProductByID(ctx context.Context, productID int64) (model.Product, error)
}

type Customers interface {
	CreateCustomer(ctx context.Context, customer *model.Customer) error
}

type Handler struct {
	products  Products
	customers Customers
}

func New(products Products, customers Customers) http.Handler {
	handler := &Handler{products: products, customers: customers}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /products", handler.createProduct)
	mux.HandleFunc("GET /products/{id}", handler.getProduct)
	mux.HandleFunc("POST /customers", handler.createCustomer)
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

func (h *Handler) createProduct(writer http.ResponseWriter, request *http.Request) {
	var body productRequest
	if !decode(writer, request, &body) {
		return
	}

	product := model.Product{Name: body.Name, Price: body.Price, Stock: body.Stock}
	if err := h.products.CreateProduct(request.Context(), &product); err != nil {
		writeServiceError(writer, err)
		return
	}

	writeJSON(writer, http.StatusCreated, product)
}

func (h *Handler) getProduct(writer http.ResponseWriter, request *http.Request) {
	productID, err := strconv.ParseInt(request.PathValue("id"), 10, 64)
	if err != nil {
		writeError(writer, http.StatusBadRequest, "invalid product id")
		return
	}

	product, err := h.products.ProductByID(request.Context(), productID)
	if err != nil {
		writeServiceError(writer, err)
		return
	}

	writeJSON(writer, http.StatusOK, product)
}

func (h *Handler) createCustomer(writer http.ResponseWriter, request *http.Request) {
	var body customerRequest
	if !decode(writer, request, &body) {
		return
	}

	customer := model.Customer{Name: body.Name}
	if err := h.customers.CreateCustomer(request.Context(), &customer); err != nil {
		writeServiceError(writer, err)
		return
	}

	writeJSON(writer, http.StatusCreated, customer)
}

func decode(writer http.ResponseWriter, request *http.Request, target any) bool {
	if request.Header.Get("Content-Type") != "application/json" {
		writeError(writer, http.StatusUnsupportedMediaType, "content type must be application/json")
		return false
	}
	if err := json.NewDecoder(request.Body).Decode(target); err != nil {
		writeError(writer, http.StatusBadRequest, "invalid JSON")
		return false
	}

	return true
}

func writeServiceError(writer http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrInvalidProduct), errors.Is(err, service.ErrInvalidCustomer):
		writeError(writer, http.StatusBadRequest, "invalid request")
	case errors.Is(err, pgx.ErrNoRows):
		writeError(writer, http.StatusNotFound, "not found")
	default:
		writeError(writer, http.StatusInternalServerError, "internal error")
	}
}

func writeJSON(writer http.ResponseWriter, status int, value any) {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(status)
	_ = json.NewEncoder(writer).Encode(value)
}

func writeError(writer http.ResponseWriter, status int, message string) {
	writeJSON(writer, status, map[string]string{"error": message})
}
