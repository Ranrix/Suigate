package models

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	Model

	Username string `json:"username"`
	Nickname string `json:"nickname"`
	Password string `json:"-"`
	Avatar   string `json:"avatar"`

	Mobile string `json:"mobile"`
	Email  string `json:"email"`
	Status int    `json:"status"`
	// Lastloginat *time.Time `json:"lastlogin_at"`
	// Lastloginip string     `json:"lastlogin_ip"`

	LastLoginAt *time.Time     `json:"last_login_at"`
	LastLoginIP string         `json:"last_login_ip"`
	DeletedAt   gorm.DeletedAt `gorm:"index"`

	Roles []Role `gorm:"many2many:user_role;joinForeignKey:UserId;joinReferences:RoleId"`
}
type UserRoleItem struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}
type UserListItem struct {
	ID          int            `json:"id"`
	Username    string         `json:"username"`
	Nickname    string         `json:"nickname"`
	Mobile      string         `json:"mobile"`
	Email       string         `json:"email"`
	Status      int            `json:"status"`
	CreatedAt   time.Time      `json:"created_at"`
	LastLoginAt *time.Time     `json:"last_login_at"`
	LastLoginIP string         `json:"last_login_ip"`
	DeletedAt   gorm.DeletedAt `gorm:"index"`

	RoleIds []int          `json:"role_ids"`
	Roles   []UserRoleItem `json:"roles"`
}

type AddUserRequest struct {
	Username string `json:"username"`
	Nickname string `json:"nickname"`
	Password string `json:"password"`

	Mobile string `json:"mobile"`
	Email  string `json:"email"`

	Status int `json:"status"`

	RoleIds []int `json:"role_ids"`
}

type User_Role struct {
	ID     int `gorm:"primary_key" json:"id"`
	UserId int `json:"user_id"`
	RoleId int `json:"role_id"`
}

type UpdateUserRequest struct {
	ID       int
	Username string
	Nickname string
	Mobile   string
	Avatar   string
	Email    string
	Status   int

	Password string // 可选
	RoleIds  []int  `json:"role_ids"`
}

type UpdateAvatarRequest struct {
	ID     int    `json:"id" binding:"required"`
	Avatar string `json:"avatar" binding:"required"`
}
