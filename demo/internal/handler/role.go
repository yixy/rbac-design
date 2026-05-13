package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"rbac-design/internal/db"
	"rbac-design/internal/model"
)

func CreateRole(c *gin.Context) {
	var req struct {
		RoleID       string `json:"role_id" binding:"required"`
		RoleName     string `json:"role_name" binding:"required"`
		ParentRoleID string `json:"parent_role_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	role := model.Role{
		RoleID:       req.RoleID,
		RoleName:     req.RoleName,
		ParentRoleID: req.ParentRoleID,
	}
	if err := db.GetDB().Create(&role).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, role)
}

func ListRoles(c *gin.Context) {
	var roles []model.Role
	db.GetDB().Where("is_deleted = 0").Find(&roles)
	c.JSON(http.StatusOK, roles)
}
