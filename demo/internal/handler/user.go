package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"rbac-design/internal/db"
	"rbac-design/internal/model"
	"rbac-design/internal/service"
)

func CreateUser(c *gin.Context) {
	var req struct {
		Username string `json:"username" binding:"required"`
		UserName string `json:"user_name"`
		Email    string `json:"email" binding:"required"`
		Phone    string `json:"phone"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	hash, algo, err := service.HashPassword(req.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "hash failed"})
		return
	}
	user := model.User{
		UserID:       "usr_" + req.Username,
		Username:     req.Username,
		UserName:     req.UserName,
		Email:        req.Email,
		Phone:        req.Phone,
		PasswordHash: hash,
		PasswordSalt: "",
		PasswordAlgo: algo,
	}
	if err := db.GetDB().Create(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, user)
}

func ListUsers(c *gin.Context) {
	var users []model.User
	db.GetDB().Where("is_deleted = 0").Find(&users)
	c.JSON(http.StatusOK, users)
}
