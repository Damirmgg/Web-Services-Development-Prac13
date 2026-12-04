# Product Inventory API — учёт товаров на складе

Практическая работа, Модуль 13 «Работа с PostgreSQL», CSE5032 Разработка веб-сервисов.

Go 1.22+, `net/http`, `database/sql` + драйвер `pgx`. Данные хранятся в PostgreSQL, ORM и фреймворков нет.

## Структура

```
ProductInventoryAPI/
├── main.go                          — DATABASE_URL, подключение, маршруты, logging, запуск :8080
├── main_test.go                     — тесты HTTP-слоя (хранилище подменено, база не нужна)
├── models/product.go                — структура Product
├── database/postgres.go             — sql.Open + db.Ping + настройки пула
├── repository/product_repository.go — весь SQL: Query, QueryRow, Exec, Scan
├── handlers/product_handler.go      — HTTP: параметры, проверка JSON, статусы
├── sql/init.sql                     — таблица products + 6 товаров
├── requests.http                    — запросы для проверки
└── go.mod
```

## Запуск на Windows

1. **PostgreSQL.** Установи с https://www.postgresql.org/download/windows/ (вместе с ним ставится pgAdmin).
   Запомни пароль пользователя `postgres`.
2. **База и таблица.** В pgAdmin: Databases → Create → Database → `inventory_db`.
   Затем на `inventory_db` → Query Tool → открой `sql/init.sql` → F5.
   Или в PowerShell (путь к psql зависит от версии):
   ```powershell
   & "C:\Program Files\PostgreSQL\17\bin\psql.exe" -U postgres -c "CREATE DATABASE inventory_db;"
   & "C:\Program Files\PostgreSQL\17\bin\psql.exe" -U postgres -d inventory_db -f sql\init.sql
   ```
3. **Драйвер.** В папке проекта:
   ```powershell
   go get github.com/jackc/pgx/v5/stdlib
   go mod tidy
   ```
4. **Строка подключения** (действует в текущем окне терминала):
   ```powershell
   $env:DATABASE_URL = "postgres://postgres:ТВОЙ_ПАРОЛЬ@localhost:5432/inventory_db?sslmode=disable"
   ```
   Если в пароле есть `@`, `:`, `/` или `#`, их надо закодировать: `@` → `%40`, `#` → `%23`.
5. **Запуск:**
   ```powershell
   go run .
   ```
   В консоли должно появиться «Подключено к PostgreSQL».

## Тесты

```powershell
go test -v ./...
```

## Маршруты

| Метод  | Маршрут                         | Успех | Ошибки        | SQL                                   |
|--------|---------------------------------|-------|---------------|---------------------------------------|
| GET    | /products                       | 200   | 500           | `db.Query` SELECT                     |
| GET    | /products?category=Electronics  | 200   | 500           | `db.Query` SELECT … WHERE             |
| GET    | /products/{id}                  | 200   | 400, 404      | `db.QueryRow` SELECT … WHERE id = $1  |
| POST   | /products                       | 201   | 400           | `db.QueryRow` INSERT … RETURNING id   |
| PUT    | /products/{id}                  | 200   | 400, 404      | `db.Exec` UPDATE + RowsAffected       |
| DELETE | /products/{id}                  | 204   | 400, 404      | `db.Exec` DELETE + RowsAffected       |

## Проверка в PostgreSQL

После POST, PUT и DELETE выполни в pgAdmin или psql:

```sql
SELECT * FROM products ORDER BY id;
```
