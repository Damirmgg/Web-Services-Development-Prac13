// Package database отвечает за подключение к PostgreSQL.
package database

import (
	"database/sql"
	"fmt"
	"time"

	// Драйвер pgx регистрирует себя в database/sql под именем "pgx".
	// Подчёркивание: сам пакет мы не вызываем, нужен только его init().
	_ "github.com/jackc/pgx/v5/stdlib"
)

// Connect открывает пул соединений и проверяет, что база отвечает.
// dsn — строка подключения, например:
// postgres://postgres:ПАРОЛЬ@localhost:5432/inventory_db?sslmode=disable
func Connect(dsn string) (*sql.DB, error) {
	// sql.Open НЕ подключается к базе: он только создаёт объект пула.
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("sql.Open: %w", err)
	}

	// Настройки пула: сколько соединений держать открытыми одновременно.
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)

	// Ping — первое настоящее обращение к PostgreSQL.
	// Неверный пароль, имя базы или выключенный сервер обнаружатся здесь.
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("db.Ping: %w", err)
	}

	return db, nil
}
