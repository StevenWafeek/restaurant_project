package models

import "project/db"

type Menu struct {
	ID              int64    `json:"id"`
	Name            string   `json:"name" binding:"required"`
	Price           float64  `json:"price" binding:"required"`
	Category        string   `json:"category" binding:"required"`
	Availability    bool     `json:"availability"`
	DiscountPercent *float64 `json:"discountPercent" binding:"omitempty,gte=0,lte=100"`
	ImageURL        string   `json:"imageUrl"`
}

var Menus []Menu

// func init() {
// 	Menus = []Menu{
// 		{ID: 1, Name: "Margherita Pizza", Price: 8.99, Category: "Main Course", Availability: true},
// 		{ID: 2, Name: "Caesar Salad", Price: 6.99, Category: "Appetizer", Availability: true},
// 		{ID: 3, Name: "Chicken Burger", Price: 7.99, Category: "Main Course", Availability: true},
// 	}
// }

func (m *Menu) SaveMenu() error {
	query := `
	INSERT INTO menus (name, price, category, availability, discount_percent, image_url)
	 VALUES (?, ?, ?, ?, ?, ?)
	 `
	stmt, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()

	result, err := stmt.Exec(m.Name, m.Price, m.Category, m.Availability, m.DiscountPercent, m.ImageURL)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	m.ID = id

	// lastID++
	// m.ID = lastID

	return err
	// Menus = append(Menus, *menu)
}

func GetMenus() ([]Menu, error) {
	query := `SELECT id, name, price, category, availability, discount_percent, COALESCE(image_url, '') FROM menus`

	rows, err := db.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var m []Menu

	for rows.Next() {
		var menu Menu
		err := rows.Scan(&menu.ID, &menu.Name, &menu.Price, &menu.Category, &menu.Availability, &menu.DiscountPercent, &menu.ImageURL)
		if err != nil {
			return nil, err
		}
		m = append(m, menu)
	}
	return m, nil
}

func GetMenuByID(id int64) (*Menu, error) {
	query := `SELECT id, name, price, category, availability, discount_percent, COALESCE(image_url, '') FROM menus WHERE id = ?`
	var menu Menu
	row := db.DB.QueryRow(query, id)

	err := row.Scan(&menu.ID, &menu.Name, &menu.Price, &menu.Category, &menu.Availability, &menu.DiscountPercent, &menu.ImageURL)
	if err != nil {
		return nil, err
	}

	return &menu, nil
}

func (menu Menu) UpdateMenuById() error {
	query := `
	UPDATE menus
	SET name = ?, price = ?, category = ?, availability = ?, discount_percent = ?, image_url = ?
	WHERE id = ?`
	stmt, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()
	_, err = stmt.Exec(menu.Name, menu.Price, menu.Category, menu.Availability, menu.DiscountPercent, menu.ImageURL, menu.ID)
	return err

}
func (menu Menu) DeleteMenuById() error {
	query := `DELETE FROM menus WHERE id = ?`
	stmt, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()
	_, err = stmt.Exec(menu.ID)
	return err

}
