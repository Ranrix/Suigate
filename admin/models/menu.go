package models

import "gorm.io/gorm"

type Menu struct {
	Model

	ParentID   int            `json:"parent_id"`
	Title      string         `json:"title"`
	Path       string         `json:"path"`
	Component  string         `json:"component" `
	Icon       string         `json:"icon"`
	Permission string         `json:"permission"`
	Type       MenuType       `json:"type"`
	Status     int            `json:"status" `
	Sort       int            `json:"sort"`
	DeletedAt  gorm.DeletedAt `gorm:"index"`

	Children []*Menu `gorm:"-" json:"children,omitempty"`
}

type MenuType int

const (
	MenuTypeDir    MenuType = 1 // 目录
	MenuTypeMenu   MenuType = 2 // 菜单
	MenuTypeButton MenuType = 3 // 按钮
)

// MenuVO 返回给前端的菜单结构
type MenuVO struct {
	ID        int       `json:"id"`
	ParentID  int       `json:"parentId"`
	Title     string    `json:"title"`
	Path      string    `json:"path"`
	Component string    `json:"component"`
	Icon      string    `json:"icon"`
	Sort      int       `json:"sort"`
	Children  []*MenuVO `json:"children,omitempty"`
}

// LoginResponse 登录响应
type LoginResponse struct {
	Token       string    `json:"token"`
	Menus       []*MenuVO `json:"menus"`
	Permissions []string  `json:"permissions"`
}

type MenuRequest struct {
	ParentID   int      `json:"parent_id"`
	Title      string   `json:"title" binding:"required"`
	Path       string   `json:"path"`
	Component  string   `json:"component"`
	Icon       string   `json:"icon"`
	Permission string   `json:"permission"`
	Type       MenuType `json:"type" binding:"required"`
	Status     int      `json:"status"`
	Sort       int      `json:"sort"`
}

type MenuStatusRequest struct {
	Status int `json:"status"`
}
