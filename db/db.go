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
	seedMenus()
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
		availability BOOLEAN DEFAULT true,
		discount_percent REAL,
		image_url TEXT NOT NULL DEFAULT ''
	);`

	_, err = DB.Exec(createMenuTable)
	if err != nil {
		panic("Failed to create menus table: " + err.Error())
	}

	ensureMenuColumn("discount_percent", "REAL")
	ensureMenuColumn("image_url", "TEXT NOT NULL DEFAULT ''")
}

func ensureMenuColumn(name, columnType string) {
	rows, err := DB.Query("PRAGMA table_info(menus)")
	if err != nil {
		panic("Failed to inspect menus table: " + err.Error())
	}
	defer rows.Close()

	for rows.Next() {
		var cid int
		var columnName, dataType string
		var notNull, primaryKey int
		var defaultValue sql.NullString
		if err := rows.Scan(&cid, &columnName, &dataType, &notNull, &defaultValue, &primaryKey); err != nil {
			panic("Failed to inspect menus table: " + err.Error())
		}
		if columnName == name {
			return
		}
	}
	if err := rows.Err(); err != nil {
		panic("Failed to inspect menus table: " + err.Error())
	}
	if err := rows.Close(); err != nil {
		panic("Failed to inspect menus table: " + err.Error())
	}
	if _, err := DB.Exec(fmt.Sprintf("ALTER TABLE menus ADD COLUMN %s %s", name, columnType)); err != nil {
		panic("Failed to add menus column: " + err.Error())
	}
}

func seedMenus() {
	var count int
	if err := DB.QueryRow("SELECT COUNT(*) FROM menus").Scan(&count); err != nil {
		panic("Failed to check menu seed state: " + err.Error())
	}
	if count > 0 {
		return
	}

	samples := []struct {
		name     string
		price    float64
		category string
	}{
		{"Lemon Herb Roast Chicken", 18.50, "Main Dish"},
		{"Mushroom Tagliatelle", 16.00, "Main Dish"},
		{"Crispy Salmon Bowl", 19.25, "Main Dish"},
		{"Charred Broccolini", 7.00, "Side Dish"},
		{"Truffle Parmesan Fries", 6.50, "Side Dish"},
		{"Roasted Garlic Potatoes", 5.75, "Side Dish"},
	}
	for _, sample := range samples {
		if _, err := DB.Exec(
			"INSERT INTO menus (name, price, category, availability) VALUES (?, ?, ?, ?)",
			sample.name, sample.price, sample.category, true,
		); err != nil {
			panic("Failed to seed sample menus: " + err.Error())
		}
	}
}
