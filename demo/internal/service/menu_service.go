package service

import (
	"rbac-design/internal/db"
	"rbac-design/internal/model"
)

type MenuNode struct {
	MenuCode  string      `json:"menu_code"`
	MenuName  string      `json:"menu_name"`
	Icon      string      `json:"icon"`
	Route     string      `json:"route"`
	SortOrder int         `json:"sort_order"`
	Children  []*MenuNode `json:"children"`
}

func BuildMenuTree() []*MenuNode {
	var menus []model.Menu
	db.GetDB().Where("is_deleted = 0 AND is_visible = 1").Find(&menus)

	var hierarchy []model.MenuHierarchy
	db.GetDB().Where("is_deleted = 0 AND is_visible = 1").Order("sort_order asc").Find(&hierarchy)

	menuMap := make(map[string]*MenuNode)
	for _, m := range menus {
		menuMap[m.MenuCode] = &MenuNode{
			MenuCode: m.MenuCode,
			MenuName: m.MenuName,
			Icon:     m.Icon,
			Route:    m.Route,
		}
	}

	var roots []*MenuNode
	for _, h := range hierarchy {
		node, ok := menuMap[h.MenuCode]
		if !ok {
			continue
		}
		node.SortOrder = h.SortOrder
		if h.ParentMenuCode == "" {
			roots = append(roots, node)
		} else if parent, ok := menuMap[h.ParentMenuCode]; ok {
			parent.Children = append(parent.Children, node)
		}
	}
	return roots
}
