package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"rbac-design/internal/db"
	"rbac-design/internal/model"
	"rbac-design/internal/service"
)

func CreateMenu(c *gin.Context) {
	var menu model.Menu
	if err := c.ShouldBindJSON(&menu); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := db.GetDB().Create(&menu).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, menu)
}

func CreateMenuHierarchy(c *gin.Context) {
	var h model.MenuHierarchy
	if err := c.ShouldBindJSON(&h); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := db.GetDB().Create(&h).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, h)
}

func GetMenuTree(c *gin.Context) {
	tree := service.BuildMenuTree()
	c.JSON(http.StatusOK, tree)
}
