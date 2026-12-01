package routes

import (
	"database/sql"
	"errors"
	"math"
	"net/http"
	"time"

	"project/db"

	"github.com/gin-gonic/gin"
)

const (
	pointsPerCashOrder = 10
	pointsPerMeal      = 50
	maxOrderLines      = 50
	maxItemQuantity    = 20
)

type orderItemRequest struct {
	MenuID   int64 `json:"menuId" binding:"required,gt=0"`
	Quantity int   `json:"quantity" binding:"required,gt=0,lte=20"`
}

type createOrderRequest struct {
	Items         []orderItemRequest `json:"items" binding:"required,min=1,max=50"`
	PaymentMethod string             `json:"paymentMethod" binding:"required,oneof=cash points"`
}

type orderItemResponse struct {
	Name      string  `json:"name"`
	Quantity  int     `json:"quantity"`
	UnitPrice float64 `json:"unitPrice"`
}

type orderResponse struct {
	ID           int64               `json:"id"`
	Total        float64             `json:"total"`
	PointsEarned int                 `json:"pointsEarned"`
	PointsSpent  int                 `json:"pointsSpent"`
	CreatedAt    time.Time           `json:"createdAt"`
	Items        []orderItemResponse `json:"items"`
}

type profileResponse struct {
	Email  string          `json:"email"`
	Points int             `json:"points"`
	Orders []orderResponse `json:"orders"`
}

func GetProfile(c *gin.Context) {
	email, ok := c.Get("email")
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "invalid user"})
		return
	}

	var profile profileResponse
	err := db.DB.QueryRow(
		"SELECT email, points_balance FROM users WHERE email = ? AND role = 'user'",
		email,
	).Scan(&profile.Email, &profile.Points)
	if errors.Is(err, sql.ErrNoRows) {
		c.JSON(http.StatusNotFound, gin.H{"message": "user not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "could not load profile"})
		return
	}

	rows, err := db.DB.Query(
		"SELECT id, total, points_earned, points_spent, created_at FROM orders WHERE user_id = (SELECT id FROM users WHERE email = ?) ORDER BY id DESC",
		profile.Email,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "could not load orders"})
		return
	}
	defer rows.Close()

	profile.Orders = make([]orderResponse, 0)
	for rows.Next() {
		var order orderResponse
		var createdAt string
		if err := rows.Scan(&order.ID, &order.Total, &order.PointsEarned, &order.PointsSpent, &createdAt); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "could not load orders"})
			return
		}
		order.CreatedAt, err = time.Parse("2006-01-02 15:04:05", createdAt)
		if err != nil {
			order.CreatedAt, err = time.Parse(time.RFC3339, createdAt)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"message": "could not load orders"})
				return
			}
		}
		profile.Orders = append(profile.Orders, order)
	}
	if err := rows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "could not load orders"})
		return
	}
	if err := rows.Close(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "could not load orders"})
		return
	}
	for index := range profile.Orders {
		profile.Orders[index].Items, err = loadOrderItems(profile.Orders[index].ID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "could not load order items"})
			return
		}
	}

	c.JSON(http.StatusOK, profile)
}

func CreateOrder(c *gin.Context) {
	createOrder(c, true)
}

func CreateGuestOrder(c *gin.Context) {
	createOrder(c, false)
}

func createOrder(c *gin.Context, customer bool) {
	var request createOrderRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid order"})
		return
	}
	if len(request.Items) > maxOrderLines {
		c.JSON(http.StatusBadRequest, gin.H{"message": "too many items"})
		return
	}
	if !customer && request.PaymentMethod != "cash" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "guest orders cannot use points"})
		return
	}

	tx, err := db.DB.Begin()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "could not create order"})
		return
	}
	defer tx.Rollback()

	var userID any
	var pointsBalance int
	if customer {
		email, ok := c.Get("email")
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"message": "invalid user"})
			return
		}
		var customerID int64
		err = tx.QueryRow(
			"SELECT id, points_balance FROM users WHERE email = ? AND role = 'user'",
			email,
		).Scan(&customerID, &pointsBalance)
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"message": "user not found"})
			return
		}
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "could not create order"})
			return
		}
		userID = customerID
	}

	items := make([]orderItemResponse, 0, len(request.Items))
	seen := make(map[int64]bool, len(request.Items))
	totalCents := int64(0)
	totalQuantity := 0
	for _, requestedItem := range request.Items {
		if requestedItem.MenuID <= 0 || requestedItem.Quantity <= 0 || requestedItem.Quantity > maxItemQuantity || seen[requestedItem.MenuID] {
			c.JSON(http.StatusBadRequest, gin.H{"message": "invalid order items"})
			return
		}
		seen[requestedItem.MenuID] = true
		totalQuantity += requestedItem.Quantity
		if totalQuantity > 100 {
			c.JSON(http.StatusBadRequest, gin.H{"message": "order quantity is too large"})
			return
		}

		var name string
		var price float64
		var availability bool
		var discount sql.NullFloat64
		err := tx.QueryRow(
			"SELECT name, price, availability, discount_percent FROM menus WHERE id = ?",
			requestedItem.MenuID,
		).Scan(&name, &price, &availability, &discount)
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusBadRequest, gin.H{"message": "a selected meal is no longer available"})
			return
		}
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "could not validate order items"})
			return
		}
		if !availability || price < 0 {
			c.JSON(http.StatusBadRequest, gin.H{"message": name + " is not available"})
			return
		}
		if discount.Valid {
			price *= 1 - discount.Float64/100
		}
		price = math.Round(price*100) / 100
		totalCents += int64(math.Round(price*100)) * int64(requestedItem.Quantity)
		items = append(items, orderItemResponse{
			Name:      name,
			Quantity:  requestedItem.Quantity,
			UnitPrice: price,
		})
	}

	pointsSpent := 0
	pointsEarned := 0
	total := float64(totalCents) / 100
	if request.PaymentMethod == "points" {
		pointsSpent = totalQuantity * pointsPerMeal
		pointsEarned = 0
		total = 0
		if pointsBalance < pointsSpent {
			c.JSON(http.StatusBadRequest, gin.H{"message": "not enough points to redeem these meals"})
			return
		}
		result, err := tx.Exec(
			"UPDATE users SET points_balance = points_balance - ? WHERE id = ? AND points_balance >= ?",
			pointsSpent, userID, pointsSpent,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "could not redeem points"})
			return
		}
		affected, err := result.RowsAffected()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "could not redeem points"})
			return
		}
		if affected != 1 {
			c.JSON(http.StatusBadRequest, gin.H{"message": "not enough points to redeem these meals"})
			return
		}
	} else if customer {
		pointsEarned = pointsPerCashOrder
		if _, err := tx.Exec(
			"UPDATE users SET points_balance = points_balance + ? WHERE id = ?",
			pointsEarned, userID,
		); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "could not award points"})
			return
		}
	}

	result, err := tx.Exec(
		"INSERT INTO orders (user_id, total, points_earned, points_spent) VALUES (?, ?, ?, ?)",
		userID, total, pointsEarned, pointsSpent,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "could not save order"})
		return
	}
	orderID, err := result.LastInsertId()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "could not save order"})
		return
	}
	for _, item := range items {
		if _, err := tx.Exec(
			"INSERT INTO order_items (order_id, menu_name, unit_price, quantity) VALUES (?, ?, ?, ?)",
			orderID, item.Name, item.UnitPrice, item.Quantity,
		); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "could not save order items"})
			return
		}
	}
	if err := tx.Commit(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "could not complete order"})
		return
	}

	response := gin.H{
		"id":           orderID,
		"total":        total,
		"pointsEarned": pointsEarned,
		"pointsSpent":  pointsSpent,
		"items":        items,
	}
	if customer {
		response["pointsBalance"] = pointsBalance + pointsEarned - pointsSpent
	}
	c.JSON(http.StatusCreated, response)
}

func loadOrderItems(orderID int64) ([]orderItemResponse, error) {
	rows, err := db.DB.Query(
		"SELECT menu_name, quantity, unit_price FROM order_items WHERE order_id = ? ORDER BY id",
		orderID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]orderItemResponse, 0)
	for rows.Next() {
		var item orderItemResponse
		if err := rows.Scan(&item.Name, &item.Quantity, &item.UnitPrice); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}
