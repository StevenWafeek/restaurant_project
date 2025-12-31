package routes

import (
	"net/http"
	"project/models"
	"strconv"

	"github.com/gin-gonic/gin"
)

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
