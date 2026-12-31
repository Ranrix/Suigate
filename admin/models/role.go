package models

import (
	"gorm.io/gorm"
)

type Role struct {
	Model

	Name        string `json:"name"`
	Code        string `json:"code"`
	Description string `json:"description"`
	Status      int    `json:"status"`
	Sort        int    `json:"sort"`

	DeletedAt gorm.DeletedAt `gorm:"index"`
}

type Role_Menu struct {
	ID     int `gorm:"primary_key" json:"id"`
	RoleId int `json:"role_id"`
	MenuId int `json:"menu_id"`
}

type SaveRoleMenusRequest struct {
	//RoleId  int   `json:"roleId"  binding:"required"`
	MenuIds []int `json:"menuIds" binding:"required"`
}
