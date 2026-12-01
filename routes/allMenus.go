package routes

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"project/models"
	"strconv"

	"github.com/gin-gonic/gin"
)

const maxMenuImageSize = 5 << 20

func HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
	})
}
func GetAllMenus(c *gin.Context) {
	Menus, err := models.GetMenus()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "could not fetch menus"})
		return
	}

	c.JSON(http.StatusOK, Menus)

}

func GetMenu(context *gin.Context) {
	menuID, err := strconv.ParseInt(context.Param("id"), 10, 64)

	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "error in fetching id"})
		return
	}
	menu, err := models.GetMenuByID(menuID)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "could not fetch menu"})
		return
	}
	context.JSON(http.StatusOK, menu)

}

func AddMenu(c *gin.Context) {

	var newMenu models.Menu

	err := c.ShouldBindJSON(&newMenu)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "error in addmenu"})
		return
	}
	err = newMenu.SaveMenu()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, newMenu)
}

func UpdateMenu(context *gin.Context) {

	menuID, err := strconv.ParseInt(context.Param("id"), 10, 64)

	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "error in fetching id"})
		return
	}
	_, err = models.GetMenuByID(menuID)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "could not fetch menu"})
		return
	}

	var newMenu models.Menu

	err = context.ShouldBindJSON(&newMenu)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "could not bind json"})
		return
	}
	newMenu.ID = menuID
	err = newMenu.UpdateMenuById()
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "could not update menu"})
		return
	}
	context.JSON(http.StatusOK, gin.H{"message": "updated successfully"})

}

func DeleteMenu(context *gin.Context) {

	menuID, err := strconv.ParseInt(context.Param("id"), 10, 64)

	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "error in fetching id"})
		return
	}
	menu, err := models.GetMenuByID(menuID)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "could not fetch menu"})
		return
	}
	err = menu.DeleteMenuById()
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "could not delete menu"})
		return
	}

	context.JSON(http.StatusOK, gin.H{"message": "deleted successfully"})
}

func UploadMenuImage(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxMenuImageSize+(1<<20))
	file, _, err := c.Request.FormFile("image")
	if err != nil {
		var maxBytesError *http.MaxBytesError
		if errors.As(err, &maxBytesError) {
			c.JSON(http.StatusRequestEntityTooLarge, gin.H{"message": "image must be 5 MB or smaller"})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"message": "an image file is required"})
		return
	}
	defer file.Close()

	data, err := io.ReadAll(io.LimitReader(file, maxMenuImageSize+1))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "could not read image"})
		return
	}
	if len(data) > maxMenuImageSize {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"message": "image must be 5 MB or smaller"})
		return
	}

	contentType := http.DetectContentType(data)
	extensions := map[string]string{
		"image/jpeg": ".jpg",
		"image/png":  ".png",
		"image/webp": ".webp",
		"image/gif":  ".gif",
	}
	extension, ok := extensions[contentType]
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"message": "image must be JPEG, PNG, WebP, or GIF"})
		return
	}

	var randomName [16]byte
	if _, err := rand.Read(randomName[:]); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "could not save image"})
		return
	}
	filename := hex.EncodeToString(randomName[:]) + extension
	if err := os.MkdirAll("./uploads", 0755); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "could not save image"})
		return
	}
	path := filepath.Join("./uploads", filename)
	if err := os.WriteFile(path, data, 0644); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "could not save image"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"imageUrl": "/uploads/" + filename})
}
