package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"rbac-design/internal/db"
	"rbac-design/internal/model"
	"rbac-design/internal/service"
)

type LoginReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func Login(c *gin.Context) {
	var req LoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}
	var user model.User
	if err := db.GetDB().Where("username = ? AND is_deleted = 0 AND status = 1", req.Username).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}
	if !service.CheckPassword(req.Password, user.PasswordHash) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}

	var deps []model.UserDepartment
	db.GetDB().Where("user_id = ? AND is_deleted = 0", user.UserID).Find(&deps)
	depIDs := make([]string, len(deps))
	for i, d := range deps {
		depIDs[i] = d.DepID
	}

	var roles []model.UserRole
	db.GetDB().Where("user_id = ? AND is_deleted = 0", user.UserID).Find(&roles)
	roleIDs := make([]string, len(roles))
	for i, r := range roles {
		roleIDs[i] = r.RoleID
	}

	token, err := service.GenerateToken(&user, depIDs, roleIDs)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "token generation failed"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"token": token})
}
