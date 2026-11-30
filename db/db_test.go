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
	if !columns["discount_percent"] || !columns["image_url"] {
		t.Fatalf("migrated menu columns = %v, want discount_percent and image_url", columns)
	}
}
