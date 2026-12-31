package service

import (
	"sui-admin/models"
	"sui-admin/pkg/e"
	"sui-admin/pkg/password"
	"sui-admin/repository"
)

func GetUserList() (list []models.User, total int64, err error) {
	return repository.GetUserList()
}
func GetNewUserList() (list []models.UserListItem, total int64, err error) {
	return repository.GetNewUserList()
}
func GetUserByID(id int) (user *models.User, err error) {
	return repository.GetUserByID(id)
}

func AddUser(user models.AddUserRequest) error {
	hashedPassword, err := password.Hash(user.Password)
	if err != nil {
		return err
	}
	tx := repository.GetDB().Begin()
	if tx.Error != nil {
		return tx.Error
	}
	user.Password = hashedPassword
	userinfo := models.User{
		Username: user.Username,
		Nickname: user.Nickname,
		Password: user.Password,
		Mobile:   user.Mobile,
		Email:    user.Email,
		Status:   user.Status,
	}
	// 创建用户
	if err := repository.AddUser(tx, &userinfo); err != nil {
		tx.Rollback()
		return err
	}
	// 此时 user.ID 已经有值
	// 创建角色关联
	for _, roleId := range user.RoleIds {
		userRole := models.User_Role{
			UserId: userinfo.ID,
			RoleId: roleId,
		}
		if err := repository.AddUserRole(tx, &userRole); err != nil {
			tx.Rollback()
			return err
		}
	}
	return tx.Commit().Error
}

// func UpdateUser(user *models.User) error {
// 	user.Password, _ = util.HashPassword(user.Password)
// 	return repository.UpdateUser(user)
// }

func UpdateUser(req models.UpdateUserRequest) error {
	tx := repository.GetDB().Begin()
	if tx.Error != nil {
		return tx.Error
	}
	// 1. 更新用户基础信息
	updateData := map[string]interface{}{
		"nickname": req.Nickname,
		"mobile":   req.Mobile,
		"email":    req.Email,
		"status":   req.Status,
	}
	// 👉 只有传了密码才更新
	if req.Password != "" {
		hash, err := password.Hash(req.Password)
		if err != nil {
			tx.Rollback()
			return err
		}
		updateData["password"] = hash
	}
	if err := repository.UpdateUser(tx, req.ID, updateData); err != nil {
		tx.Rollback()
		return err
	}
	// 2. 删除旧角色
	if err := repository.DeleteUserRoleByUserId(tx, req.ID); err != nil {
		tx.Rollback()
		return err
	}
	// 3. 插入新角色（关键！）
	for _, roleId := range req.RoleIds {
		if err := repository.AddUserRole(tx, &models.User_Role{
			UserId: req.ID,
			RoleId: roleId,
		}); err != nil {
			tx.Rollback()
			return err
		}
	}
	return tx.Commit().Error
}

func DeleteUser(id int) error {
	return repository.DeleteUser(id)
}

func ResetUserPassword(userID int) (string, error) {
	temporaryPassword, err := password.GenerateTemporary()
	if err != nil {
		return "", err
	}
	hashPwd, err := password.HashTemporary(temporaryPassword)
	if err != nil {
		return "", err
	}
	if err := repository.UpdateUserPassword(userID, hashPwd); err != nil {
		return "", err
	}
	return temporaryPassword, nil
}

// 获取用户字典（id -> name）
func GetUserDict() (map[string]string, error) {
	return repository.GetUserDict()
}

//

func GetUserRoles(userID int) (models.Role, error) {
	return repository.GetUserRoles(userID)
}

func ChangePassword(userID int, oldPassword, newPassword string) error {
	user, err := repository.GetUserByID(userID)
	if err != nil {
		return e.ErrUserNotFound
	}
	// 验证旧密码
	if _, err := password.Verify(user.Password, oldPassword); err != nil {
		return e.ErrPasswordWrong // 见下方 errors 定义
	}

	// 新密码不能与旧密码相同
	if _, err := password.Verify(user.Password, newPassword); err == nil {
		return e.ErrPasswordSame
	}

	hashed, err := password.Hash(newPassword)
	if err != nil {
		return err
	}

	return repository.UpdateUserPassword(userID, hashed)
}

// 验证用户名
func CheckUsernameAvailable(username string) (bool, error) {
	return repository.IsUsernameAvailable(username)
}

// 更换头像
func UpdateAvatar(req models.UpdateAvatarRequest) error {
	return repository.UpdateUserAvatar(req.ID, req.Avatar)
}
