package main

import (
	"log"

	"github.com/casbin/casbin/v3"
	"github.com/gin-gonic/gin"
	"rbac-design/internal/adapter"
	"rbac-design/internal/db"
	"rbac-design/internal/handler"
	"rbac-design/internal/middleware"
)

func main() {
	// Database
	if err := db.Init("rbac.db"); err != nil {
		log.Fatal(err)
	}
	if err := db.AutoMigrate(); err != nil {
		log.Fatal(err)
	}

	// Casbin
	casbinAdapter := adapter.New(db.GetDB())
	enforcer, err := casbin.NewEnforcer("model.conf", casbinAdapter)
	if err != nil {
		log.Fatal(err)
	}
	handler.SetEnforcer(enforcer)

	// Gin routes
	r := gin.Default()

	// Public route
	r.POST("/api/login", handler.Login)

	// Protected routes
	api := r.Group("/api")
	api.Use(middleware.JWTAuth())
	api.Use(middleware.RBAC(enforcer))
	{
		// User management
		api.GET("/users", handler.ListUsers)
		api.POST("/users", handler.CreateUser)

		// Role management
		api.GET("/roles", handler.ListRoles)
		api.POST("/roles", handler.CreateRole)

		// Resource management
		api.GET("/resources", handler.ListResources)
		api.POST("/resources", handler.CreateResource)

		// Permission management
		api.GET("/permissions", handler.ListPolicies)
		api.POST("/permissions", handler.AddPolicy)
		api.DELETE("/permissions/:id", handler.RemovePolicy)

		// Menu management
		api.POST("/menus", handler.CreateMenu)
		api.POST("/menu-hierarchy", handler.CreateMenuHierarchy)
		api.GET("/menu-tree", handler.GetMenuTree)
	}

	log.Println("server running on :8080")
	r.Run(":8080")
}
