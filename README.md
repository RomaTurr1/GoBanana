# Go Rubezh

Простой backend сервер на Go Gin PostgreSQL.

## Что есть

- сервер на 8080
- GET /ping
- GET /users
- PostgreSQL
- таблица users
- middleware logger
- структура по папкам

## Запуск

В PostgreSQL должны быть данные:

user postgres  
password postgres  
dbname postgres  
port 5432

Команды:

```bash
go mod tidy
go run main.go
```

Проверка:

http://localhost:8080/ping

http://localhost:8080/users
