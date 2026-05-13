package model

type Resource struct {
	ResCode     string `gorm:"column:res_code;primaryKey"`
	ResName     string `gorm:"column:res_name;not null"`
	ResType     string `gorm:"column:res_type;not null;default:api"`
	Description string `gorm:"column:description;default:''"`
	IsDeleted   int    `gorm:"column:is_deleted;not null;default:0"`
	CreatedAt   string `gorm:"column:created_at;default:(datetime('now'))"`
	UpdatedAt   string `gorm:"column:updated_at;default:(datetime('now'))"`
}

func (Resource) TableName() string { return "resources" }

type Action struct {
	ActionCode string `gorm:"column:action_code;primaryKey"`
	ActionName string `gorm:"column:action_name;not null"`
	IsDeleted  int    `gorm:"column:is_deleted;not null;default:0"`
	CreatedAt  string `gorm:"column:created_at;default:(datetime('now'))"`
	UpdatedAt  string `gorm:"column:updated_at;default:(datetime('now'))"`
}

func (Action) TableName() string { return "actions" }
