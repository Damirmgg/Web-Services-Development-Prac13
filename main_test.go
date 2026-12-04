package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"productinventoryapi/handlers"
	"productinventoryapi/models"
	"productinventoryapi/repository"
)

// fakeStore ведёт себя как репозиторий, но хранит товары в памяти.
// Так HTTP-слой проверяется без запущенного PostgreSQL.
// Сам SQL проверяется вручную в базе (см. README, раздел «Проверка в PostgreSQL»).
type fakeStore struct {
	items  []models.Product
	nextID int
	fail   bool // имитация упавшей базы
}

var errDown = errors.New("connection refused")

func newFakeStore() *fakeStore {
	return &fakeStore{
		items: []models.Product{ // те же данные, что в sql/init.sql
			{ID: 1, Name: "Ноутбук Lenovo ThinkPad E14", Category: "Electronics", Price: 389990, Quantity: 12},
			{ID: 2, Name: "Смартфон Samsung Galaxy A55", Category: "Electronics", Price: 189990, Quantity: 25},
			{ID: 3, Name: "Монитор LG 27 дюймов", Category: "Electronics", Price: 129990, Quantity: 15},
			{ID: 4, Name: "Офисное кресло Ergo", Category: "Furniture", Price: 74990, Quantity: 8},
			{ID: 5, Name: "Стол письменный 120x60", Category: "Furniture", Price: 45990, Quantity: 5},
			{ID: 6, Name: "Бумага A4, 500 листов", Category: "Office", Price: 2990, Quantity: 200},
		},
		nextID: 7,
	}
}

func (s *fakeStore) List(category string) ([]models.Product, error) {
	if s.fail {
		return nil, errDown
	}
	out := []models.Product{}
	for _, p := range s.items {
		if category == "" || strings.EqualFold(p.Category, category) {
			out = append(out, p)
		}
	}
	return out, nil
}

func (s *fakeStore) GetByID(id int) (models.Product, error) {
	if s.fail {
		return models.Product{}, errDown
	}
	for _, p := range s.items {
		if p.ID == id {
			return p, nil
		}
	}
	return models.Product{}, repository.ErrNotFound
}

func (s *fakeStore) Create(p models.Product) (models.Product, error) {
	if s.fail {
		return models.Product{}, errDown
	}
	p.ID = s.nextID
	s.nextID++
	s.items = append(s.items, p)
	return p, nil
}

func (s *fakeStore) Update(id int, price float64, qty int) (models.Product, error) {
	for i := range s.items {
		if s.items[i].ID == id {
			s.items[i].Price, s.items[i].Quantity = price, qty
			return s.items[i], nil
		}
	}
	return models.Product{}, repository.ErrNotFound
}

func (s *fakeStore) Delete(id int) error {
	for i, p := range s.items {
		if p.ID == id {
			s.items = append(s.items[:i], s.items[i+1:]...)
			return nil
		}
	}
	return repository.ErrNotFound
}

func newServer() (http.Handler, *fakeStore) {
	store := newFakeStore()
	return NewRouter(handlers.NewProductHandler(store)), store
}

func do(h http.Handler, method, url, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, url, strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

const newProduct = `{"name":"Клавиатура Logitech K120","category":"Electronics","price":8990,"quantity":40}`

// Таблица «Проверка работоспособности» из задания + дополнительные случаи.
func TestRoutes(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		url        string
		body       string
		wantStatus int
		wantCount  int // -1 = не проверяем
	}{
		// из задания
		{"все товары", "GET", "/products", "", 200, 6},
		{"товар 1", "GET", "/products/1", "", 200, -1},
		{"добавление", "POST", "/products", newProduct, 201, -1},
		{"изменение", "PUT", "/products/1", `{"price":379990,"quantity":10}`, 200, -1},
		{"удаление", "DELETE", "/products/1", "", 204, -1},
		{"категория Electronics", "GET", "/products?category=Electronics", "", 200, 3},
		{"товар 999", "GET", "/products/999", "", 404, -1},
		{"отрицательная цена", "POST", "/products", `{"name":"X","category":"Y","price":-5,"quantity":1}`, 400, -1},
		// дополнительно
		{"главная", "GET", "/", "", 200, -1},
		{"категория без учёта регистра", "GET", "/products?category=electronics", "", 200, 3},
		{"пустая категория", "GET", "/products?category=Toys", "", 200, 0},
		{"некорректный ID", "GET", "/products/abc", "", 400, -1},
		{"ID = 0", "GET", "/products/0", "", 400, -1},
		{"отрицательное количество", "POST", "/products", `{"name":"X","category":"Y","price":5,"quantity":-1}`, 400, -1},
		{"нет цены", "POST", "/products", `{"name":"X","category":"Y","quantity":1}`, 400, -1},
		{"пустое название", "POST", "/products", `{"name":"  ","category":"Y","price":1,"quantity":1}`, 400, -1},
		{"название длиннее 100", "POST", "/products", `{"name":"` + strings.Repeat("я", 101) + `","category":"Y","price":1,"quantity":1}`, 400, -1},
		{"цена 0 допустима", "POST", "/products", `{"name":"Образец","category":"Promo","price":0,"quantity":1}`, 201, -1},
		{"битый JSON", "POST", "/products", `{"name":`, 400, -1},
		{"неизвестное поле", "POST", "/products", `{"nmae":"X","category":"Y","price":1,"quantity":1}`, 400, -1},
		{"PUT без количества", "PUT", "/products/1", `{"price":100}`, 400, -1},
		{"PUT отрицательная цена", "PUT", "/products/1", `{"price":-1,"quantity":1}`, 400, -1},
		{"PUT товара 999", "PUT", "/products/999", `{"price":1,"quantity":1}`, 404, -1},
		{"PUT некорректный ID", "PUT", "/products/abc", `{"price":1,"quantity":1}`, 400, -1},
		{"удаление 999", "DELETE", "/products/999", "", 404, -1},
		{"PATCH не поддерживается", "PATCH", "/products/1", "", 405, -1},
		{"неизвестный маршрут", "GET", "/unknown", "", 404, -1},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h, _ := newServer()
			rec := do(h, tc.method, tc.url, tc.body)
			if rec.Code != tc.wantStatus {
				t.Fatalf("%s %s: статус %d, ожидался %d; тело: %s", tc.method, tc.url, rec.Code, tc.wantStatus, rec.Body)
			}
			if tc.wantCount >= 0 {
				var list []models.Product
				if err := json.NewDecoder(rec.Body).Decode(&list); err != nil {
					t.Fatalf("ответ не список: %v", err)
				}
				if len(list) != tc.wantCount {
					t.Fatalf("получено %d товаров, ожидалось %d", len(list), tc.wantCount)
				}
			}
		})
	}
}

// Сценарий из задания: добавить -> изменить -> удалить -> проверить.
func TestCRUDFlow(t *testing.T) {
	h, _ := newServer()

	rec := do(h, "POST", "/products", newProduct)
	var created models.Product
	json.NewDecoder(rec.Body).Decode(&created)
	if rec.Code != 201 || created.ID != 7 || rec.Header().Get("Location") != "/products/7" {
		t.Fatalf("POST: %d %+v %q", rec.Code, created, rec.Header().Get("Location"))
	}

	rec = do(h, "PUT", "/products/7", `{"price":7990.499,"quantity":35}`)
	var updated models.Product
	json.NewDecoder(rec.Body).Decode(&updated)
	if rec.Code != 200 || updated.Price != 7990.5 || updated.Quantity != 35 || updated.Name != created.Name {
		t.Fatalf("PUT: %d %+v", rec.Code, updated)
	}

	if rec := do(h, "DELETE", "/products/7", ""); rec.Code != 204 || rec.Body.Len() != 0 {
		t.Fatalf("DELETE: %d %q", rec.Code, rec.Body)
	}
	if rec := do(h, "GET", "/products/7", ""); rec.Code != 404 {
		t.Fatalf("GET после удаления: %d", rec.Code)
	}
}

// Если база недоступна, клиент получает 500 без подробностей.
func TestDatabaseDown(t *testing.T) {
	h, store := newServer()
	store.fail = true
	rec := do(h, "GET", "/products", "")
	if rec.Code != 500 || strings.Contains(rec.Body.String(), "connection refused") {
		t.Fatalf("статус %d, тело %s", rec.Code, rec.Body)
	}
}
