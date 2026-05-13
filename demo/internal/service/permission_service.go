package service

import (
	"errors"

	"github.com/casbin/casbin/v3"
	"rbac-design/internal/db"
	"rbac-design/internal/model"
)

type AddPolicyReq struct {
	RoleID     string `json:"role_id" binding:"required"`
	Domain     string `json:"domain" binding:"required"`
	ResCode    string `json:"res_code" binding:"required"`
	ActionCode string `json:"action_code" binding:"required"`
}

func AddPolicy(enforcer *casbin.Enforcer, req AddPolicyReq) error {
	var count int64
	db.GetDB().Model(&model.Role{}).Where("role_id = ? AND is_deleted = 0", req.RoleID).Count(&count)
	if count == 0 {
		return errors.New("role not found")
	}
	db.GetDB().Model(&model.Resource{}).Where("res_code = ? AND is_deleted = 0", req.ResCode).Count(&count)
	if count == 0 {
		return errors.New("resource not found")
	}
	db.GetDB().Model(&model.Action{}).Where("action_code = ? AND is_deleted = 0", req.ActionCode).Count(&count)
	if count == 0 {
		return errors.New("action not found")
	}

	rule := model.CasbinRule{
		Ptype:      "p",
		RoleID:     req.RoleID,
		Domain:     req.Domain,
		ResCode:    req.ResCode,
		ActionCode: req.ActionCode,
	}
	if err := db.GetDB().Create(&rule).Error; err != nil {
		return err
	}
	return enforcer.LoadPolicy()
}

func RemovePolicy(enforcer *casbin.Enforcer, id string) error {
	if err := db.GetDB().Delete(&model.CasbinRule{}, id).Error; err != nil {
		return err
	}
	return enforcer.LoadPolicy()
}

func ListPolicies(roleID string) ([]model.CasbinRule, error) {
	var rules []model.CasbinRule
	q := db.GetDB().Model(&model.CasbinRule{})
	if roleID != "" {
		q = q.Where("role_id = ?", roleID)
	}
	if err := q.Find(&rules).Error; err != nil {
		return nil, err
	}
	return rules, nil
}
