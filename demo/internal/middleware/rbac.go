package middleware

import (
	"net/http"

	"github.com/casbin/casbin/v3"
	"github.com/gin-gonic/gin"
	"rbac-design/internal/service"
)

func RBAC(enforcer *casbin.Enforcer) gin.HandlerFunc {
	return func(c *gin.Context) {
		claims, _ := c.MustGet("claims").(*service.Claims)

		obj := c.FullPath()
		act := resolveAction(c.Request.Method)

		dom := resolveDomain(c, claims)

		for _, role := range claims.Roles {
			ok, _ := enforcer.Enforce(role, dom, obj, act)
			if ok {
				c.Next()
				return
			}
		}
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "forbidden"})
	}
}

func resolveAction(method string) string {
	switch method {
	case "GET":
		return "read"
	case "POST", "PUT", "PATCH":
		return "write"
	case "DELETE":
		return "delete"
	default:
		return "read"
	}
}

func resolveDomain(c *gin.Context, claims *service.Claims) string {
	if depID := c.Param("dep_id"); depID != "" {
		return depID
	}
	if depID := c.Query("domain"); depID != "" {
		return depID
	}
	if len(claims.DepIDs) > 0 {
		return claims.DepIDs[0]
	}
	return "*"
}
