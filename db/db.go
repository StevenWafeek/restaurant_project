package db

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

var DB *sql.DB

func InitDB() {
	var err error
	DB, err = sql.Open("sqlite", "./api.db")
	if err != nil {
		panic("Failed to connect to DB: " + err.Error())
	}

	CreateEventTables()
	fmt.Println("✅ Database initialized and tables created")
}

func CreateEventTables() {
	createUserTable := `
	CREATE TABLE IF NOT EXISTS users (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	email TEXT NOT NULL UNIQUE,
	password TEXT NOT NULL,
	role TEXT NOT NULL DEFAULT 'user'
	)
	`
	_, err := DB.Exec(createUserTable)
	if err != nil {
		panic("Failed to create users table: " + err.Error())
	}
	createMenuTable := `
	CREATE TABLE IF NOT EXISTS menus (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		price REAL NOT NULL,
		category TEXT NOT NULL,
		availability BOOLEAN DEFAULT true
	);`

	_, err = DB.Exec(createMenuTable)
	if err != nil {
		panic("Failed to create menus table: " + err.Error())
	}
}
