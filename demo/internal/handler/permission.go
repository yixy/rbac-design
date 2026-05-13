package handler

import (
	"net/http"

	"github.com/casbin/casbin/v3"
	"github.com/gin-gonic/gin"
	"rbac-design/internal/service"
)

var enforcerInstance *casbin.Enforcer

func SetEnforcer(e *casbin.Enforcer) {
	enforcerInstance = e
}

func AddPolicy(c *gin.Context) {
	var req service.AddPolicyReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := service.AddPolicy(enforcerInstance, req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "policy added"})
}

func RemovePolicy(c *gin.Context) {
	id := c.Param("id")
	if err := service.RemovePolicy(enforcerInstance, id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "policy removed"})
}

func ListPolicies(c *gin.Context) {
	roleID := c.Query("role_id")
	rules, err := service.ListPolicies(roleID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, rules)
}
