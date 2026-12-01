package routes

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/gin-gonic/gin"
)

func uploadImageRequest(t *testing.T, data []byte, filename string) *httptest.ResponseRecorder {
	t.Helper()
	body := new(bytes.Buffer)
	writer := multipart.NewWriter(body)
	part, err := writer.CreateFormFile("image", filename)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	request := httptest.NewRequest(http.MethodPost, "/", body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	response := httptest.NewRecorder()
	router := gin.New()
	router.POST("/", UploadMenuImage)
	router.ServeHTTP(response, request)
	return response
}

func TestUploadMenuImageStoresSupportedImage(t *testing.T) {
	gin.SetMode(gin.TestMode)
	t.Chdir(t.TempDir())

	png := []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR\x00\x00\x00\x01")
	response := uploadImageRequest(t, png, "dish.png")
	if response.Code != http.StatusCreated {
		t.Fatalf("upload status = %d, want %d: %s", response.Code, http.StatusCreated, response.Body)
	}

	var result struct {
		ImageURL string `json:"imageUrl"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if filepath.Base(result.ImageURL) == "." || filepath.Ext(result.ImageURL) != ".png" {
		t.Fatalf("uploaded image URL = %q, want a generated .png path", result.ImageURL)
	}
	if _, err := os.Stat(filepath.Join("uploads", filepath.Base(result.ImageURL))); err != nil {
		t.Fatalf("uploaded image was not written: %v", err)
	}
}

func TestUploadMenuImageRejectsNonImage(t *testing.T) {
	gin.SetMode(gin.TestMode)
	t.Chdir(t.TempDir())

	response := uploadImageRequest(t, []byte("not an image"), "dish.txt")
	if response.Code != http.StatusBadRequest {
		t.Fatalf("non-image upload status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}
