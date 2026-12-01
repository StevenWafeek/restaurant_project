package routes

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"project/db"
	"project/utils"

	"github.com/gin-gonic/gin"
)

func setupOrderTest(t *testing.T, points int) (string, func()) {
	t.Helper()
	previousDB := db.DB
	testDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	testDB.SetMaxOpenConns(1)
	db.DB = testDB
	db.CreateEventTables()
	db.CreateOrderTables()
	if _, err := db.DB.Exec(
		"INSERT INTO users (email, password, role, points_balance) VALUES (?, ?, ?, ?)",
		"customer@example.com", "password", "user", points,
	); err != nil {
		t.Fatal(err)
	}
	if _, err := db.DB.Exec(
		"INSERT INTO menus (name, price, category, availability, discount_percent) VALUES (?, ?, ?, ?, ?)",
		"Roast Chicken", 12.00, "Main Dish", true, 25.0,
	); err != nil {
		t.Fatal(err)
	}

	token, err := utils.GenerateToken("customer@example.com", "user")
	if err != nil {
		t.Fatal(err)
	}
	cleanup := func() {
		db.DB = previousDB
		if err := testDB.Close(); err != nil {
			t.Errorf("close order test database: %v", err)
		}
	}
	return token, cleanup
}

func submitOrder(t *testing.T, token, body string) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST("/orders", AuthMiddleware(), UserMiddleware(), CreateOrder)
	request := httptest.NewRequest(http.MethodPost, "/orders", strings.NewReader(body))
	request.Header.Set("Authorization", "Bearer "+token)
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	return response
}

func requestProfile(t *testing.T, token string) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/profile", AuthMiddleware(), UserMiddleware(), GetProfile)
	request := httptest.NewRequest(http.MethodGet, "/profile", nil)
	request.Header.Set("Authorization", "Bearer "+token)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	return response
}

func submitGuestOrder(t *testing.T, body string) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST("/guest-orders", CreateGuestOrder)
	request := httptest.NewRequest(http.MethodPost, "/guest-orders", strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	return response
}

func TestCreateCashOrderAwardsPointsAndUsesMenuPrice(t *testing.T) {
	token, cleanup := setupOrderTest(t, 0)
	defer cleanup()

	response := submitOrder(t, token, `{"paymentMethod":"cash","items":[{"menuId":1,"quantity":2}]}`)
	if response.Code != http.StatusCreated {
		t.Fatalf("order status = %d, want %d: %s", response.Code, http.StatusCreated, response.Body)
	}

	var result struct {
		Total         float64 `json:"total"`
		PointsEarned  int     `json:"pointsEarned"`
		PointsBalance int     `json:"pointsBalance"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.Total != 18 || result.PointsEarned != 10 || result.PointsBalance != 10 {
		t.Fatalf("order result = %+v, want total 18, 10 earned, 10 balance", result)
	}
}

func TestCreatePointsOrderRejectsInsufficientPoints(t *testing.T) {
	token, cleanup := setupOrderTest(t, 40)
	defer cleanup()

	response := submitOrder(t, token, `{"paymentMethod":"points","items":[{"menuId":1,"quantity":1}]}`)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("order status = %d, want %d: %s", response.Code, http.StatusBadRequest, response.Body)
	}

	var points int
	if err := db.DB.QueryRow("SELECT points_balance FROM users WHERE email = ?", "customer@example.com").Scan(&points); err != nil {
		t.Fatal(err)
	}
	if points != 40 {
		t.Fatalf("points balance = %d, want unchanged balance 40", points)
	}
}

func TestCreatePointsOrderRedeemsOneMeal(t *testing.T) {
	token, cleanup := setupOrderTest(t, 60)
	defer cleanup()

	response := submitOrder(t, token, `{"paymentMethod":"points","items":[{"menuId":1,"quantity":1}]}`)
	if response.Code != http.StatusCreated {
		t.Fatalf("order status = %d, want %d: %s", response.Code, http.StatusCreated, response.Body)
	}

	var total float64
	var spent, earned int
	if err := db.DB.QueryRow("SELECT total, points_spent, points_earned FROM orders WHERE id = 1").Scan(&total, &spent, &earned); err != nil {
		t.Fatal(err)
	}
	var balance int
	if err := db.DB.QueryRow("SELECT points_balance FROM users WHERE email = ?", "customer@example.com").Scan(&balance); err != nil {
		t.Fatal(err)
	}
	if total != 0 || spent != pointsPerMeal || earned != 0 || balance != 10 {
		t.Fatalf("redeemed order total=%v spent=%d earned=%d balance=%d", total, spent, earned, balance)
	}
}

func TestProfileReturnsPointsAndOrderHistory(t *testing.T) {
	token, cleanup := setupOrderTest(t, 0)
	defer cleanup()

	orderResponse := submitOrder(t, token, `{"paymentMethod":"cash","items":[{"menuId":1,"quantity":1}]}`)
	if orderResponse.Code != http.StatusCreated {
		t.Fatalf("order status = %d, want %d: %s", orderResponse.Code, http.StatusCreated, orderResponse.Body)
	}

	response := requestProfile(t, token)
	if response.Code != http.StatusOK {
		t.Fatalf("profile status = %d, want %d: %s", response.Code, http.StatusOK, response.Body)
	}
	var result struct {
		Email  string `json:"email"`
		Points int    `json:"points"`
		Orders []struct {
			PointsEarned int `json:"pointsEarned"`
			Items        []struct {
				Name     string `json:"name"`
				Quantity int    `json:"quantity"`
			} `json:"items"`
		} `json:"orders"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.Email != "customer@example.com" || result.Points != 10 || len(result.Orders) != 1 {
		t.Fatalf("profile = %+v, want customer, 10 points, and one order", result)
	}
	if result.Orders[0].PointsEarned != 10 || len(result.Orders[0].Items) != 1 || result.Orders[0].Items[0].Name != "Roast Chicken" {
		t.Fatalf("profile order = %+v, want one Roast Chicken order earning 10 points", result.Orders[0])
	}
}

func TestAdminCannotAccessCustomerProfile(t *testing.T) {
	_, cleanup := setupOrderTest(t, 0)
	defer cleanup()
	token, err := utils.GenerateToken("admin@example.com", "admin")
	if err != nil {
		t.Fatal(err)
	}

	response := requestProfile(t, token)
	if response.Code != http.StatusForbidden {
		t.Fatalf("admin profile status = %d, want %d: %s", response.Code, http.StatusForbidden, response.Body)
	}
}

func TestGuestOrderDoesNotRequireOrEarnPoints(t *testing.T) {
	_, cleanup := setupOrderTest(t, 35)
	defer cleanup()

	response := submitGuestOrder(t, `{"paymentMethod":"cash","items":[{"menuId":1,"quantity":1}]}`)
	if response.Code != http.StatusCreated {
		t.Fatalf("guest order status = %d, want %d: %s", response.Code, http.StatusCreated, response.Body)
	}
	var result map[string]any
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if _, exists := result["pointsBalance"]; exists {
		t.Fatal("guest order response unexpectedly includes a points balance")
	}
	if earned, ok := result["pointsEarned"].(float64); !ok || earned != 0 {
		t.Fatalf("guest points earned = %v, want 0", result["pointsEarned"])
	}

	var orderUserID sql.NullInt64
	var pointsEarned int
	if err := db.DB.QueryRow("SELECT user_id, points_earned FROM orders WHERE id = 1").Scan(&orderUserID, &pointsEarned); err != nil {
		t.Fatal(err)
	}
	if orderUserID.Valid || pointsEarned != 0 {
		t.Fatalf("guest order linked to user=%v and earned=%d points, want no user and 0 points", orderUserID, pointsEarned)
	}
	var balance int
	if err := db.DB.QueryRow("SELECT points_balance FROM users WHERE email = ?", "customer@example.com").Scan(&balance); err != nil {
		t.Fatal(err)
	}
	if balance != 35 {
		t.Fatalf("existing user's points = %d, want unchanged balance 35", balance)
	}
}

func TestGuestOrderCannotRedeemPoints(t *testing.T) {
	_, cleanup := setupOrderTest(t, 100)
	defer cleanup()

	response := submitGuestOrder(t, `{"paymentMethod":"points","items":[{"menuId":1,"quantity":1}]}`)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("guest redemption status = %d, want %d: %s", response.Code, http.StatusBadRequest, response.Body)
	}
	var count int
	if err := db.DB.QueryRow("SELECT COUNT(*) FROM orders").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("guest orders = %d, want none after rejected redemption", count)
	}
}
