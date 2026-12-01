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
	ensureUserColumn("points_balance", "INTEGER NOT NULL DEFAULT 0")
	CreateOrderTables()
}

func ensureUserColumn(name, columnType string) {
	rows, err := DB.Query("PRAGMA table_info(users)")
	if err != nil {
		panic("Failed to inspect users table: " + err.Error())
	}
	defer rows.Close()

	for rows.Next() {
		var cid int
		var columnName, dataType string
		var notNull, primaryKey int
		var defaultValue sql.NullString
		if err := rows.Scan(&cid, &columnName, &dataType, &notNull, &defaultValue, &primaryKey); err != nil {
			panic("Failed to inspect users table: " + err.Error())
		}
		if columnName == name {
			return
		}
	}
	if err := rows.Err(); err != nil {
		panic("Failed to inspect users table: " + err.Error())
	}
	if err := rows.Close(); err != nil {
		panic("Failed to inspect users table: " + err.Error())
	}
	if _, err := DB.Exec(fmt.Sprintf("ALTER TABLE users ADD COLUMN %s %s", name, columnType)); err != nil {
		panic("Failed to add users column: " + err.Error())
	}
}

func CreateOrderTables() {
	_, err := DB.Exec(`
		CREATE TABLE IF NOT EXISTS orders (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER,
			total REAL NOT NULL,
			points_earned INTEGER NOT NULL DEFAULT 0,
			points_spent INTEGER NOT NULL DEFAULT 0,
			created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
		);
		CREATE TABLE IF NOT EXISTS order_items (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			order_id INTEGER NOT NULL,
			menu_name TEXT NOT NULL,
			unit_price REAL NOT NULL,
			quantity INTEGER NOT NULL
		);
	`)
	if err != nil {
		panic("Failed to create order tables: " + err.Error())
	}
	ensureOrdersAllowGuests()
}

func ensureOrdersAllowGuests() {
	rows, err := DB.Query("PRAGMA table_info(orders)")
	if err != nil {
		panic("Failed to inspect orders table: " + err.Error())
	}

	userIDRequired := false
	for rows.Next() {
		var cid int
		var columnName, dataType string
		var notNull, primaryKey int
		var defaultValue sql.NullString
		if err := rows.Scan(&cid, &columnName, &dataType, &notNull, &defaultValue, &primaryKey); err != nil {
			rows.Close()
			panic("Failed to inspect orders table: " + err.Error())
		}
		if columnName == "user_id" {
			userIDRequired = notNull != 0
		}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		panic("Failed to inspect orders table: " + err.Error())
	}
	if err := rows.Close(); err != nil {
		panic("Failed to inspect orders table: " + err.Error())
	}
	if !userIDRequired {
		return
	}

	tx, err := DB.Begin()
	if err != nil {
		panic("Failed to migrate guest orders: " + err.Error())
	}
	defer tx.Rollback()

	_, err = tx.Exec(`
		CREATE TABLE orders_guest_migration (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER,
			total REAL NOT NULL,
			points_earned INTEGER NOT NULL DEFAULT 0,
			points_spent INTEGER NOT NULL DEFAULT 0,
			created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		panic("Failed to migrate guest orders: " + err.Error())
	}
	if _, err := tx.Exec(`
		INSERT INTO orders_guest_migration (id, user_id, total, points_earned, points_spent, created_at)
		SELECT id, user_id, total, points_earned, points_spent, created_at FROM orders
	`); err != nil {
		panic("Failed to preserve existing orders: " + err.Error())
	}
	if _, err := tx.Exec("DROP TABLE orders"); err != nil {
		panic("Failed to migrate guest orders: " + err.Error())
	}
	if _, err := tx.Exec("ALTER TABLE orders_guest_migration RENAME TO orders"); err != nil {
		panic("Failed to migrate guest orders: " + err.Error())
	}
	if err := tx.Commit(); err != nil {
		panic("Failed to migrate guest orders: " + err.Error())
	}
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
