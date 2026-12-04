// Package repository содержит весь SQL. Только этот слой знает,
// что данные лежат в PostgreSQL; обработчики работают с моделями.
package repository

import (
	"database/sql"
	"errors"
	"fmt"

	"productinventoryapi/models"
)

// ErrNotFound — товара с таким ID нет.
var ErrNotFound = errors.New("product not found")

// ErrConstraint — PostgreSQL отклонил данные (CHECK, длина строки, диапазон).
var ErrConstraint = errors.New("data rejected by database constraint")

// ProductRepository выполняет SQL-запросы к таблице products.
type ProductRepository struct {
	db *sql.DB
}

func NewProductRepository(db *sql.DB) *ProductRepository {
	return &ProductRepository{db: db}
}

// Список колонок в одном месте: порядок должен совпадать с rows.Scan.
const productColumns = "id, name, category, price, quantity"

// List возвращает все товары или товары одной категории.
// Фильтр выполняет PostgreSQL (WHERE), а не Go после загрузки всех строк.
func (r *ProductRepository) List(category string) ([]models.Product, error) {
	var (
		rows *sql.Rows
		err  error
	)
	if category == "" {
		rows, err = r.db.Query(
			"SELECT " + productColumns + " FROM products ORDER BY id")
	} else {
		// $1 — параметр. Значение уходит в базу отдельно от текста запроса,
		// поэтому SQL-инъекция невозможна.
		rows, err = r.db.Query(
			"SELECT "+productColumns+" FROM products "+
				"WHERE LOWER(category) = LOWER($1) ORDER BY id",
			category)
	}
	if err != nil {
		return nil, fmt.Errorf("query products: %w", err)
	}
	defer rows.Close() // обязательно: иначе соединение не вернётся в пул

	products := []models.Product{} // не nil: в JSON будет [], а не null
	for rows.Next() {
		var p models.Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Category, &p.Price, &p.Quantity); err != nil {
			return nil, fmt.Errorf("scan product: %w", err)
		}
		products = append(products, p)
	}
	// rows.Err сообщает об ошибке, которая оборвала цикл rows.Next.
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate products: %w", err)
	}
	return products, nil
}

// GetByID ищет один товар.
func (r *ProductRepository) GetByID(id int) (models.Product, error) {
	var p models.Product
	err := r.db.QueryRow(
		"SELECT "+productColumns+" FROM products WHERE id = $1",
		id,
	).Scan(&p.ID, &p.Name, &p.Category, &p.Price, &p.Quantity)

	if errors.Is(err, sql.ErrNoRows) {
		return models.Product{}, ErrNotFound
	}
	if err != nil {
		return models.Product{}, fmt.Errorf("get product %d: %w", id, err)
	}
	return p, nil
}

// Create добавляет товар. RETURNING id возвращает номер, который выдал SERIAL.
func (r *ProductRepository) Create(p models.Product) (models.Product, error) {
	err := r.db.QueryRow(
		"INSERT INTO products (name, category, price, quantity) "+
			"VALUES ($1, $2, $3, $4) RETURNING id",
		p.Name, p.Category, p.Price, p.Quantity,
	).Scan(&p.ID)

	if err != nil {
		return models.Product{}, wrapDBError("insert product", err)
	}
	return p, nil
}

// Update меняет цену и количество. Exec не возвращает строк,
// поэтому факт обновления проверяем через RowsAffected.
func (r *ProductRepository) Update(id int, price float64, quantity int) (models.Product, error) {
	res, err := r.db.Exec(
		"UPDATE products SET price = $1, quantity = $2 WHERE id = $3",
		price, quantity, id,
	)
	if err != nil {
		return models.Product{}, wrapDBError("update product", err)
	}

	n, err := res.RowsAffected()
	if err != nil {
		return models.Product{}, fmt.Errorf("rows affected: %w", err)
	}
	if n == 0 {
		return models.Product{}, ErrNotFound
	}

	// Возвращаем товар целиком, уже с новыми значениями.
	return r.GetByID(id)
}

// Delete удаляет товар.
func (r *ProductRepository) Delete(id int) error {
	res, err := r.db.Exec("DELETE FROM products WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("delete product %d: %w", id, err)
	}

	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected: %w", err)
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// wrapDBError превращает ошибки ограничений PostgreSQL в ErrConstraint.
// Коды SQLSTATE: 23514 — нарушен CHECK, 22001 — строка длиннее VARCHAR(n),
// 22003 — число вне диапазона типа, 23502 — NULL в колонке NOT NULL.
// Ошибка pgx (*pgconn.PgError) имеет метод SQLState(), его и проверяем.
func wrapDBError(op string, err error) error {
	var pgErr interface{ SQLState() string }
	if errors.As(err, &pgErr) {
		switch pgErr.SQLState() {
		case "23514", "22001", "22003", "23502":
			return fmt.Errorf("%s: %w: %v", op, ErrConstraint, err)
		}
	}
	return fmt.Errorf("%s: %w", op, err)
}
