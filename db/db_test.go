package db

import (
	"database/sql"
	"testing"
)

func TestInitDBSeedsSampleDishes(t *testing.T) {
	previousDB := DB
	t.Chdir(t.TempDir())
	InitDB()
	initializedDB := DB
	t.Cleanup(func() {
		DB = previousDB
		if err := initializedDB.Close(); err != nil {
			t.Errorf("close initialized database: %v", err)
		}
	})

	var mainDishes, sideDishes int
	if err := DB.QueryRow("SELECT COUNT(*) FROM menus WHERE category = ?", "Main Dish").Scan(&mainDishes); err != nil {
		t.Fatal(err)
	}
	if err := DB.QueryRow("SELECT COUNT(*) FROM menus WHERE category = ?", "Side Dish").Scan(&sideDishes); err != nil {
		t.Fatal(err)
	}
	if mainDishes != 3 || sideDishes != 3 {
		t.Fatalf("seeded dishes = %d main and %d side, want 3 of each", mainDishes, sideDishes)
	}
}

func TestCreateEventTablesAddsMenuColumns(t *testing.T) {
	previousDB := DB
	t.Chdir(t.TempDir())

	legacyDB, err := sql.Open("sqlite", "./api.db")
	if err != nil {
		t.Fatal(err)
	}

	if _, err := legacyDB.Exec(`CREATE TABLE menus (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		price REAL NOT NULL,
		category TEXT NOT NULL,
		availability BOOLEAN DEFAULT true
	)`); err != nil {
		t.Fatal(err)
	}
	if err := legacyDB.Close(); err != nil {
		t.Fatal(err)
	}

	DB, err = sql.Open("sqlite", "./api.db")
	if err != nil {
		t.Fatal(err)
	}
	CreateEventTables()
	migratedDB := DB
	t.Cleanup(func() {
		DB = previousDB
		if err := migratedDB.Close(); err != nil {
			t.Errorf("close migrated database: %v", err)
		}
	})

	rows, err := DB.Query("PRAGMA table_info(menus)")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	columns := make(map[string]bool)
	for rows.Next() {
		var cid int
		var name, dataType string
		var notNull, primaryKey int
		var defaultValue sql.NullString
		if err := rows.Scan(&cid, &name, &dataType, &notNull, &defaultValue, &primaryKey); err != nil {
			t.Fatal(err)
		}
		columns[name] = true
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	userRows, err := DB.Query("PRAGMA table_info(users)")
	if err != nil {
		t.Fatal(err)
	}
	userColumns := make(map[string]bool)
	for userRows.Next() {
		var cid int
		var name, dataType string
		var notNull, primaryKey int
		var defaultValue sql.NullString
		if err := userRows.Scan(&cid, &name, &dataType, &notNull, &defaultValue, &primaryKey); err != nil {
			t.Fatal(err)
		}
		userColumns[name] = true
	}
	if err := userRows.Err(); err != nil {
		t.Fatal(err)
	}
	if err := userRows.Close(); err != nil {
		t.Fatal(err)
	}
	if !columns["discount_percent"] || !columns["image_url"] || !userColumns["points_balance"] {
		t.Fatalf("migrated menu columns = %v and user columns = %v, want discount_percent, image_url, and points_balance", columns, userColumns)
	}
}

func TestCreateOrderTablesAllowsGuestOrdersAndPreservesHistory(t *testing.T) {
	previousDB := DB
	testDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	testDB.SetMaxOpenConns(1)
	DB = testDB
	t.Cleanup(func() {
		DB = previousDB
		if err := testDB.Close(); err != nil {
			t.Errorf("close order migration database: %v", err)
		}
	})

	if _, err := DB.Exec(`
		CREATE TABLE orders (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL,
			total REAL NOT NULL,
			points_earned INTEGER NOT NULL DEFAULT 0,
			points_spent INTEGER NOT NULL DEFAULT 0,
			created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
		);
		CREATE TABLE order_items (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			order_id INTEGER NOT NULL,
			menu_name TEXT NOT NULL,
			unit_price REAL NOT NULL,
			quantity INTEGER NOT NULL
		);
		INSERT INTO orders (user_id, total, points_earned, points_spent) VALUES (7, 18, 10, 0);
		INSERT INTO order_items (order_id, menu_name, unit_price, quantity) VALUES (1, 'Roast Chicken', 9, 2);
	`); err != nil {
		t.Fatal(err)
	}

	CreateOrderTables()

	rows, err := DB.Query("PRAGMA table_info(orders)")
	if err != nil {
		t.Fatal(err)
	}
	userIDNullable := false
	for rows.Next() {
		var cid, notNull, primaryKey int
		var name, dataType string
		var defaultValue sql.NullString
		if err := rows.Scan(&cid, &name, &dataType, &notNull, &defaultValue, &primaryKey); err != nil {
			t.Fatal(err)
		}
		if name == "user_id" {
			userIDNullable = notNull == 0
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if err := rows.Close(); err != nil {
		t.Fatal(err)
	}
	if !userIDNullable {
		t.Fatal("orders.user_id is still required; guest orders need a nullable user_id")
	}

	var userID sql.NullInt64
	var total float64
	var menuName string
	if err := DB.QueryRow(`
		SELECT orders.user_id, orders.total, order_items.menu_name
		FROM orders JOIN order_items ON order_items.order_id = orders.id
		WHERE orders.id = 1
	`).Scan(&userID, &total, &menuName); err != nil {
		t.Fatal(err)
	}
	if !userID.Valid || userID.Int64 != 7 || total != 18 || menuName != "Roast Chicken" {
		t.Fatalf("migrated order = user %v, total %v, item %q", userID, total, menuName)
	}
}
