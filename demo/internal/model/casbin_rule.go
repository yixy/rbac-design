package model

type CasbinRule struct {
	ID         uint   `gorm:"primaryKey;autoIncrement"`
	Ptype      string `gorm:"column:ptype;not null;default:p"`
	RoleID     string `gorm:"column:role_id;not null;default:''"`
	Domain     string `gorm:"column:domain;not null;default:''"`
	ResCode    string `gorm:"column:res_code;not null;default:''"`
	ActionCode string `gorm:"column:action_code;not null;default:''"`
	Extra1     string `gorm:"column:extra1;default:''"`
	Extra2     string `gorm:"column:extra2;default:''"`
}

func (CasbinRule) TableName() string { return "casbin_rules" }
