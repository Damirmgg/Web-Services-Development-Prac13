package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"productinventoryapi/database"
	"productinventoryapi/handlers"
	"productinventoryapi/repository"
)

// NewRouter регистрирует маршруты. Вынесен из main, чтобы тесты
// проверяли ровно тот же набор маршрутов.
func NewRouter(h *handlers.ProductHandler) *http.ServeMux {
	mux := http.NewServeMux()

	// {$} — «здесь путь заканчивается»: шаблон совпадает только с "/",
	// а неизвестные адреса ServeMux сам отклонит с 404.
	mux.HandleFunc("GET /{$}", h.Home)

	mux.HandleFunc("GET /products", h.ListProducts) // + ?category=
	mux.HandleFunc("POST /products", h.CreateProduct)
	mux.HandleFunc("GET /products/{id}", h.GetProduct)
	mux.HandleFunc("PUT /products/{id}", h.UpdateProduct)
	mux.HandleFunc("DELETE /products/{id}", h.DeleteProduct)

	return mux
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

// logging пишет в консоль метод, путь, статус и время каждого запроса.
func logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		log.Printf("%-6s %-36s %d  %v", r.Method, r.URL.RequestURI(), rec.status, time.Since(start))
	})
}

func main() {
	// Пароль не хранится в коде: строка подключения берётся из окружения.
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("Не задана переменная окружения DATABASE_URL.\n" +
			"PowerShell:  $env:DATABASE_URL = \"postgres://postgres:ПАРОЛЬ@localhost:5432/inventory_db?sslmode=disable\"")
	}

	db, err := database.Connect(dsn)
	if err != nil {
		log.Fatalf("Не удалось подключиться к PostgreSQL: %v", err)
	}
	defer db.Close()
	log.Println("Подключено к PostgreSQL")

	repo := repository.NewProductRepository(db)
	h := handlers.NewProductHandler(repo)

	addr := ":8080"
	log.Printf("Product Inventory API запущен: http://localhost%s", addr)
	log.Fatal(http.ListenAndServe(addr, logging(NewRouter(h))))
}
