package database

import (
    "database/sql"
    "fmt"
    "log"

    _ "github.com/lib/pq"
)

var DB *sql.DB

func ConnectDB() {
    connStr := "host=localhost port=5432 user=postgres password=postgres dbname=postgres sslmode=disable"

    var err error
    DB, err = sql.Open("postgres", connStr)
    if err != nil {
        log.Fatal(err)
    }

    err = DB.Ping()
    if err != nil {
        log.Fatal("Database connection error:", err)
    }

    fmt.Println("Database connected")
}

func CreateUsersTable() {
    query := `
    CREATE TABLE IF NOT EXISTS users (
        id SERIAL PRIMARY KEY,
        name VARCHAR(100),
        email VARCHAR(100)
    );`

    _, err := DB.Exec(query)
    if err != nil {
        log.Fatal(err)
    }
}

func InsertTestUsers() {
    query := `
    INSERT INTO users (name, email)
    SELECT 'Ayan', 'ayan@mail.com'
    WHERE NOT EXISTS (SELECT 1 FROM users WHERE email = 'ayan@mail.com');

    INSERT INTO users (name, email)
    SELECT 'Madiyar', 'madiyar@mail.com'
    WHERE NOT EXISTS (SELECT 1 FROM users WHERE email = 'madiyar@mail.com');

    INSERT INTO users (name, email)
    SELECT 'Dana', 'dana@mail.com'
    WHERE NOT EXISTS (SELECT 1 FROM users WHERE email = 'dana@mail.com');
    `

    _, err := DB.Exec(query)
    if err != nil {
        log.Fatal(err)
    }
}
