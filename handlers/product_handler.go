// Package handlers содержит HTTP-обработчики. Они читают запрос,
// проверяют данные, вызывают хранилище и превращают результат в JSON.
// SQL здесь нет: о базе знает только пакет repository.
package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"math"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"productinventoryapi/models"
	"productinventoryapi/repository"
)

// ProductStore — то, что обработчикам нужно от хранилища.
// Настоящая реализация — repository.ProductRepository (PostgreSQL),
// в тестах подставляется простая реализация в памяти.
type ProductStore interface {
	List(category string) ([]models.Product, error)
	GetByID(id int) (models.Product, error)
	Create(p models.Product) (models.Product, error)
	Update(id int, price float64, quantity int) (models.Product, error)
	Delete(id int) error
}

type ProductHandler struct {
	store ProductStore
}

func NewProductHandler(store ProductStore) *ProductHandler {
	return &ProductHandler{store: store}
}

// Пределы из схемы таблицы: NUMERIC(12,2) и INTEGER.
const (
	maxPrice    = 9999999999.99
	maxQuantity = math.MaxInt32
)

// ---------- помощники ----------

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

// serverError пишет подробности в лог, а клиенту — общий текст:
// детали ошибок базы наружу не отдаём.
func serverError(w http.ResponseWriter, err error) {
	log.Printf("ERROR: %v", err)
	writeError(w, http.StatusInternalServerError, "internal server error")
}

func parseID(w http.ResponseWriter, r *http.Request) (int, bool) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid product ID: "+idStr)
		return 0, false
	}
	return id, true
}

// decodeJSON читает тело запроса: не больше 1 МБ, без лишних полей,
// ровно один JSON-объект.
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(dst); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return false
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		writeError(w, http.StatusBadRequest, "body must contain a single JSON object")
		return false
	}
	return true
}

// roundPrice округляет до копеек, как это сделает NUMERIC(12,2).
func roundPrice(p float64) float64 {
	return math.Round(p*100) / 100
}

func validatePrice(p *float64) string {
	switch {
	case p == nil:
		return "price is required"
	case *p < 0:
		return "price must not be negative"
	case *p > maxPrice:
		return "price is too large"
	}
	return ""
}

func validateQuantity(q *int) string {
	switch {
	case q == nil:
		return "quantity is required"
	case *q < 0:
		return "quantity must not be negative"
	case *q > maxQuantity:
		return "quantity is too large"
	}
	return ""
}

// ---------- входные данные ----------

// Указатели позволяют отличить «поле не прислали» (nil) от «прислали 0».
type createInput struct {
	Name     string   `json:"name"`
	Category string   `json:"category"`
	Price    *float64 `json:"price"`
	Quantity *int     `json:"quantity"`
}

func (in createInput) validate() string {
	name := strings.TrimSpace(in.Name)
	category := strings.TrimSpace(in.Category)
	switch {
	case name == "":
		return "name is required"
	case utf8.RuneCountInString(name) > 100:
		return "name must be at most 100 characters"
	case category == "":
		return "category is required"
	case utf8.RuneCountInString(category) > 50:
		return "category must be at most 50 characters"
	}
	if msg := validatePrice(in.Price); msg != "" {
		return msg
	}
	return validateQuantity(in.Quantity)
}

type updateInput struct {
	Price    *float64 `json:"price"`
	Quantity *int     `json:"quantity"`
}

func (in updateInput) validate() string {
	if msg := validatePrice(in.Price); msg != "" {
		return msg
	}
	return validateQuantity(in.Quantity)
}

// ---------- обработчики ----------

// Home — GET /{$}  ({$} = путь заканчивается здесь, совпадает только с "/")
func (h *ProductHandler) Home(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, struct {
		Service string   `json:"service"`
		Storage string   `json:"storage"`
		Routes  []string `json:"routes"`
	}{
		Service: "Product Inventory API",
		Storage: "PostgreSQL (inventory_db)",
		Routes: []string{
			"GET /products",
			"GET /products?category=Electronics",
			"GET /products/{id}",
			"POST /products",
			"PUT /products/{id}",
			"DELETE /products/{id}",
		},
	})
}

// ListProducts — GET /products и GET /products?category=Electronics
func (h *ProductHandler) ListProducts(w http.ResponseWriter, r *http.Request) {
	category := strings.TrimSpace(r.URL.Query().Get("category"))

	products, err := h.store.List(category)
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, products)
}

// GetProduct — GET /products/{id}
func (h *ProductHandler) GetProduct(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}

	p, err := h.store.GetByID(id)
	switch {
	case errors.Is(err, repository.ErrNotFound):
		writeError(w, http.StatusNotFound, "product not found")
	case err != nil:
		serverError(w, err)
	default:
		writeJSON(w, http.StatusOK, p)
	}
}

// CreateProduct — POST /products
func (h *ProductHandler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	var in createInput
	if !decodeJSON(w, r, &in) {
		return
	}
	if msg := in.validate(); msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}

	created, err := h.store.Create(models.Product{
		Name:     strings.TrimSpace(in.Name),
		Category: strings.TrimSpace(in.Category),
		Price:    roundPrice(*in.Price),
		Quantity: *in.Quantity,
	})
	switch {
	case errors.Is(err, repository.ErrConstraint):
		writeError(w, http.StatusBadRequest, "data rejected by database constraint")
	case err != nil:
		serverError(w, err)
	default:
		w.Header().Set("Location", "/products/"+strconv.Itoa(created.ID))
		writeJSON(w, http.StatusCreated, created)
	}
}

// UpdateProduct — PUT /products/{id}  (меняет цену и количество)
func (h *ProductHandler) UpdateProduct(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	var in updateInput
	if !decodeJSON(w, r, &in) {
		return
	}
	if msg := in.validate(); msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}

	updated, err := h.store.Update(id, roundPrice(*in.Price), *in.Quantity)
	switch {
	case errors.Is(err, repository.ErrNotFound):
		writeError(w, http.StatusNotFound, "product not found")
	case errors.Is(err, repository.ErrConstraint):
		writeError(w, http.StatusBadRequest, "data rejected by database constraint")
	case err != nil:
		serverError(w, err)
	default:
		writeJSON(w, http.StatusOK, updated)
	}
}

// DeleteProduct — DELETE /products/{id}
func (h *ProductHandler) DeleteProduct(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}

	err := h.store.Delete(id)
	switch {
	case errors.Is(err, repository.ErrNotFound):
		writeError(w, http.StatusNotFound, "product not found")
	case err != nil:
		serverError(w, err)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}
