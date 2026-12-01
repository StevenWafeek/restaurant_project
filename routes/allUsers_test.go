package routes

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"project/db"

	"github.com/gin-gonic/gin"
)

func setupUsersDB(t *testing.T) {
	t.Helper()
	previousDB := db.DB
	testDB, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "users.db"))
	if err != nil {
		t.Fatal(err)
	}
	testDB.SetMaxOpenConns(1)
	if _, err := testDB.Exec(`CREATE TABLE users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		email TEXT NOT NULL UNIQUE,
		password TEXT NOT NULL,
		role TEXT NOT NULL DEFAULT 'user'
	)`); err != nil {
		t.Fatal(err)
	}
	db.DB = testDB
	t.Cleanup(func() {
		db.DB = previousDB
		if err := testDB.Close(); err != nil {
			t.Errorf("close test database: %v", err)
		}
	})
}

func callJSONHandler(t *testing.T, handler gin.HandlerFunc, payload string) *httptest.ResponseRecorder {
	t.Helper()
	router := gin.New()
	router.POST("/", handler)
	request := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(payload))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	return response
}

func TestSignupAlwaysCreatesRegularUser(t *testing.T) {
	gin.SetMode(gin.TestMode)
	setupUsersDB(t)

	response := callJSONHandler(t, signup, `{
		"email": "customer@example.com",
		"password": "password123",
		"role": "admin"
	}`)
	if response.Code != http.StatusCreated {
		t.Fatalf("signup status = %d, want %d: %s", response.Code, http.StatusCreated, response.Body)
	}

	var role string
	if err := db.DB.QueryRow("SELECT role FROM users WHERE email = ?", "customer@example.com").Scan(&role); err != nil {
		t.Fatal(err)
	}
	if role != "user" {
		t.Fatalf("signup role = %q, want user", role)
	}
}

func TestAdminSignupRequiresValidInvite(t *testing.T) {
	gin.SetMode(gin.TestMode)
	setupUsersDB(t)
	t.Setenv("ADMIN_SIGNUP_INVITE_CODE", "test-invite")

	payload := `{
		"email": "Admin@Example.com",
		"password": "password123",
		"inviteCode": "wrong"
	}`
	response := callJSONHandler(t, adminSignup, payload)
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("invalid invite status = %d, want %d", response.Code, http.StatusUnauthorized)
	}

	payload = `{
		"email": "Admin@Example.com",
		"password": "password123",
		"inviteCode": "test-invite"
	}`
	response = callJSONHandler(t, adminSignup, payload)
	if response.Code != http.StatusCreated {
		t.Fatalf("valid invite status = %d, want %d: %s", response.Code, http.StatusCreated, response.Body)
	}

	var role string
	if err := db.DB.QueryRow("SELECT role FROM users WHERE email = ?", "admin@example.com").Scan(&role); err != nil {
		t.Fatal(err)
	}
	if role != "admin" {
		t.Fatalf("admin signup role = %q, want admin", role)
	}

	loginResponse := callJSONHandler(t, Login, `{
		"email": "admin@example.com",
		"password": "password123"
	}`)
	if loginResponse.Code != http.StatusOK {
		t.Fatalf("login after admin signup status = %d, want %d: %s", loginResponse.Code, http.StatusOK, loginResponse.Body)
	}
}

func TestAdminSignupAlwaysAcceptsDefaultInvite(t *testing.T) {
	gin.SetMode(gin.TestMode)
	setupUsersDB(t)
	t.Setenv("ADMIN_SIGNUP_INVITE_CODE", "")

	response := callJSONHandler(t, adminSignup, `{
		"email": "default-admin@example.com",
		"password": "password123",
		"inviteCode": "NewAdminAdd"
	}`)
	if response.Code != http.StatusCreated {
		t.Fatalf("default invite status = %d, want %d: %s", response.Code, http.StatusCreated, response.Body)
	}
}
