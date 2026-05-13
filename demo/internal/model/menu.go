package model

type Menu struct {
	MenuCode  string `gorm:"column:menu_code;primaryKey"`
	MenuName  string `gorm:"column:menu_name;not null"`
	Icon      string `gorm:"column:icon;default:''"`
	Route     string `gorm:"column:route;default:''"`
	ResCode   string `gorm:"column:res_code;default:''"`
	Contact   string `gorm:"column:contact;default:''"`
	Copyright string `gorm:"column:copyright;default:''"`
	IsVisible int    `gorm:"column:is_visible;not null;default:1"`
	IsDeleted int    `gorm:"column:is_deleted;not null;default:0"`
	CreatedAt string `gorm:"column:created_at;default:(datetime('now'))"`
	UpdatedAt string `gorm:"column:updated_at;default:(datetime('now'))"`
}

func (Menu) TableName() string { return "menus" }

type MenuHierarchy struct {
	ID             uint   `gorm:"primaryKey;autoIncrement"`
	ParentMenuCode string `gorm:"column:parent_menu_code;not null;default:''"`
	MenuCode       string `gorm:"column:menu_code;not null"`
	SortOrder      int    `gorm:"column:sort_order;not null;default:0"`
	IsVisible      int    `gorm:"column:is_visible;not null;default:1"`
	IsDeleted      int    `gorm:"column:is_deleted;not null;default:0"`
	CreatedAt      string `gorm:"column:created_at;default:(datetime('now'))"`
	UpdatedAt      string `gorm:"column:updated_at;default:(datetime('now'))"`
}

func (MenuHierarchy) TableName() string { return "menu_hierarchy" }
