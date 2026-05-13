package adapter

import (
	"fmt"

	casbinModel "github.com/casbin/casbin/v3/model"
	"github.com/casbin/casbin/v3/persist"
	"gorm.io/gorm"
	"rbac-design/internal/model"
)

type CasbinAdapter struct {
	db *gorm.DB
}

func New(db *gorm.DB) *CasbinAdapter {
	return &CasbinAdapter{db: db}
}

func (a *CasbinAdapter) LoadPolicy(m casbinModel.Model) error {
	var rules []model.CasbinRule
	if err := a.db.Find(&rules).Error; err != nil {
		return err
	}
	for _, r := range rules {
		line := fmt.Sprintf("%s, %s, %s, %s, %s", r.Ptype, r.RoleID, r.Domain, r.ResCode, r.ActionCode)
		persist.LoadPolicyLine(line, m)
	}
	a.loadRoleInheritance(m)
	return nil
}

func (a *CasbinAdapter) loadRoleInheritance(m casbinModel.Model) {
	var roles []model.Role
	a.db.Where("parent_role_id != '' AND is_deleted = 0").Find(&roles)
	for _, r := range roles {
		line := fmt.Sprintf("g, %s, %s, *", r.RoleID, r.ParentRoleID)
		persist.LoadPolicyLine(line, m)
	}
}

// Stub methods to satisfy persist.Adapter interface
func (a *CasbinAdapter) SavePolicy(m casbinModel.Model) error                               { return nil }
func (a *CasbinAdapter) AddPolicy(sec string, ptype string, rule []string) error { return nil }
func (a *CasbinAdapter) RemovePolicy(sec string, ptype string, rule []string) error { return nil }
func (a *CasbinAdapter) RemoveFilteredPolicy(sec string, ptype string, fieldIndex int, fieldValues ...string) error {
	return nil
}
