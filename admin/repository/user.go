package repository

import (
	"fmt"
	"sui-admin/models"
	"sui-admin/pkg/e"

	"github.com/jinzhu/gorm"
)

func GetUserList() (list []models.User, total int64, err error) {
	err = db.Model(&models.User{}).Count(&total).Error
	if err != nil {
		return nil, 0, err
	}
	err = db.Find(&list).Error
	if err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func GetUserByID(id int) (user *models.User, err error) {
	var suser models.User
	err = db.Where("id = ? AND status = 1", id).First(&suser).Error
	if err != nil {
		return nil, err
	}
	return &suser, nil
}

//	func AddUser(user models.User) error {
//		return db.Create(user).Error
//	}
func AddUser(tx *gorm.DB, user *models.User) error {
	return tx.Create(user).Error
}
func AddUserRole(tx *gorm.DB, userRole *models.User_Role) error {
	return tx.Create(userRole).Error
}

//	func UpdateUser(user *models.User) error {
//		return db.Save(user).Error
//	}
func UpdateUser(tx *gorm.DB, id int, data map[string]interface{}) error {
	return tx.Model(&models.User{}).
		Where("id = ?", id).
		Updates(data).Error
}

func DeleteUser(id int) error {
	return db.Delete(&models.User{}, id).Error
}

func DeleteUserRoleByUserId(tx *gorm.DB, userId int) error {
	return tx.Where("user_id = ?", userId).
		Delete(&models.User_Role{}).Error
}

func GetNewUserList() (list []models.UserListItem, total int64, err error) {
	var users []models.User
	err = db.Model(&models.User{}).Count(&total).Error
	if err != nil {
		return
	}
	err = db.
		Preload("Roles").
		Find(&users).Error
	if err != nil {
		return
	}
	for _, user := range users {
		item := models.UserListItem{
			ID:        user.ID,
			Username:  user.Username,
			Nickname:  user.Nickname,
			Mobile:    user.Mobile,
			Email:     user.Email,
			Status:    user.Status,
			CreatedAt: user.CreatedAt,
		}
		for _, role := range user.Roles {
			item.RoleIds = append(item.RoleIds, role.ID)
			item.Roles = append(item.Roles, models.UserRoleItem{
				ID:   role.ID,
				Name: role.Name,
			})
		}
		list = append(list, item)
	}
	return
}

// 重置更新密码
func UpdateUserPassword(userID int, password string) error {
	return db.Model(&models.User{}).
		Where("id = ?", userID).
		Update("password", password).Error
}

// 获取用户字典（id -> name）
func GetUserDict() (map[string]string, error) {
	var users []models.User
	err := db.Select("id, nickname").Find(&users).Error
	if err != nil {
		return nil, err
	}
	dict := make(map[string]string, len(users))
	for _, u := range users {
		dict[fmt.Sprintf("%d", u.ID)] = u.Nickname
	}
	return dict, nil
}

func GetUserRoles(userID int) (models.Role, error) {
	var roles models.Role
	err := db.Select("sui_role.*").
		Joins("JOIN sui_user_role ur ON ur.role_id = sui_role.id").
		Where("ur.user_id = ?", userID).
		Find(&roles).Error
	return roles, err
}

func IsUsernameAvailable(username string) (bool, error) {
	var count int64
	err := db.Model(&models.User{}).Where("username = ?", username).Count(&count).Error
	return count == 0, err
}

func UpdateUserAvatar(userID int, avatar string) error {
	result := db.Model(&models.User{}).
		Where("id = ?", userID).
		Update("avatar", avatar)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return e.ErrUserNotFound // 按你 e 包里实际的 sentinel error 命名调整
	}
	return nil
}
