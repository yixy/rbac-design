package model

type User struct {
	UserID       string `gorm:"column:user_id;primaryKey"`
	Username     string `gorm:"column:username;not null;unique"`
	UserName     string `gorm:"column:user_name;not null;default:''"`
	Email        string `gorm:"column:email;not null;unique"`
	Phone        string `gorm:"column:phone;default:''"`
	PasswordHash string `gorm:"column:password_hash;not null"`
	PasswordSalt string `gorm:"column:password_salt;not null"`
	PasswordAlgo string `gorm:"column:password_algo;not null;default:bcrypt"`
	AlgoVersion  int    `gorm:"column:algo_version;not null;default:1"`
	Status       int    `gorm:"column:status;not null;default:1"`
	IsDeleted    int    `gorm:"column:is_deleted;not null;default:0"`
	CreatedAt    string `gorm:"column:created_at;default:(datetime('now'))"`
	UpdatedAt    string `gorm:"column:updated_at;default:(datetime('now'))"`
}

func (User) TableName() string { return "users" }

type Department struct {
	DepID       string `gorm:"column:dep_id;primaryKey"`
	DepName     string `gorm:"column:dep_name;not null"`
	DepEmail    string `gorm:"column:dep_email;default:''"`
	ParentDepID string `gorm:"column:parent_dep_id;default:''"`
	IsDeleted   int    `gorm:"column:is_deleted;not null;default:0"`
	CreatedAt   string `gorm:"column:created_at;default:(datetime('now'))"`
	UpdatedAt   string `gorm:"column:updated_at;default:(datetime('now'))"`
}

func (Department) TableName() string { return "departments" }

type UserDepartment struct {
	ID        uint   `gorm:"primaryKey;autoIncrement"`
	UserID    string `gorm:"column:user_id;not null"`
	DepID     string `gorm:"column:dep_id;not null"`
	IsDeleted int    `gorm:"column:is_deleted;not null;default:0"`
	CreatedAt string `gorm:"column:created_at;default:(datetime('now'))"`
	UpdatedAt string `gorm:"column:updated_at;default:(datetime('now'))"`
}

func (UserDepartment) TableName() string { return "user_departments" }
