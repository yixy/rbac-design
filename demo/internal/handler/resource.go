package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"rbac-design/internal/db"
	"rbac-design/internal/model"
)

func CreateResource(c *gin.Context) {
	var res model.Resource
	if err := c.ShouldBindJSON(&res); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := db.GetDB().Create(&res).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, res)
}

func ListResources(c *gin.Context) {
	var list []model.Resource
	db.GetDB().Where("is_deleted = 0").Find(&list)
	c.JSON(http.StatusOK, list)
}
