package model

type Role struct {
	RoleID       string `gorm:"column:role_id;primaryKey"`
	RoleName     string `gorm:"column:role_name;not null"`
	ParentRoleID string `gorm:"column:parent_role_id;default:''"`
	IsDeleted    int    `gorm:"column:is_deleted;not null;default:0"`
	CreatedAt    string `gorm:"column:created_at;default:(datetime('now'))"`
	UpdatedAt    string `gorm:"column:updated_at;default:(datetime('now'))"`
}

func (Role) TableName() string { return "roles" }

type UserRole struct {
	ID        uint   `gorm:"primaryKey;autoIncrement"`
	UserID    string `gorm:"column:user_id;not null"`
	RoleID    string `gorm:"column:role_id;not null"`
	IsDeleted int    `gorm:"column:is_deleted;not null;default:0"`
	CreatedAt string `gorm:"column:created_at;default:(datetime('now'))"`
	UpdatedAt string `gorm:"column:updated_at;default:(datetime('now'))"`
}

func (UserRole) TableName() string { return "user_roles" }
