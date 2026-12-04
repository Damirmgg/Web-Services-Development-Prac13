-- Product Inventory API: создание таблицы и начальные данные.
-- Сначала создайте базу (один раз):   CREATE DATABASE inventory_db;
-- Затем выполните этот файл в inventory_db:
--   psql -U postgres -d inventory_db -f sql/init.sql
-- ВНИМАНИЕ: скрипт пересоздаёт таблицу, все текущие товары будут удалены.

-- Файл сохранён в UTF-8. Без этой строки psql в консоли Windows
-- может прочитать кириллицу в кодировке WIN1251 и испортить названия.
SET client_encoding = 'UTF8';

DROP TABLE IF EXISTS products;

CREATE TABLE products (
    id       SERIAL PRIMARY KEY,
    name     VARCHAR(100)  NOT NULL,
    category VARCHAR(50)   NOT NULL,
    price    NUMERIC(12,2) NOT NULL CHECK (price >= 0),
    quantity INTEGER       NOT NULL CHECK (quantity >= 0)
);

INSERT INTO products (name, category, price, quantity) VALUES
    ('Ноутбук Lenovo ThinkPad E14',  'Electronics', 389990.00,  12),
    ('Смартфон Samsung Galaxy A55',  'Electronics', 189990.00,  25),
    ('Монитор LG 27 дюймов',         'Electronics', 129990.00,  15),
    ('Офисное кресло Ergo',          'Furniture',    74990.00,   8),
    ('Стол письменный 120x60',       'Furniture',    45990.00,   5),
    ('Бумага A4, 500 листов',        'Office',        2990.00, 200);

SELECT * FROM products ORDER BY id;
