// Package models описывает структуры данных приложения.
package models

// Product — товар на складе. Соответствует строке таблицы products.
// Теги json задают имена полей в JSON-ответах (id, name, ...).
//
// Для учебного проекта цена хранится в float64. В реальных финансовых
// расчётах нужен точный десятичный тип (например, shopspring/decimal),
// потому что float64 не может точно представить 0.1 и подобные числа.
type Product struct {
	ID       int     `json:"id"`
	Name     string  `json:"name"`
	Category string  `json:"category"`
	Price    float64 `json:"price"`
	Quantity int     `json:"quantity"`
}
