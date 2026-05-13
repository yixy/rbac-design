package db

import "rbac-design/internal/model"

func AutoMigrate() error {
	return DB.AutoMigrate(
		&model.User{},
		&model.Department{},
		&model.UserDepartment{},
		&model.Role{},
		&model.UserRole{},
		&model.Resource{},
		&model.Action{},
		&model.CasbinRule{},
		&model.Menu{},
		&model.MenuHierarchy{},
	)
}
