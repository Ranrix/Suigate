package repository

import (
	"sui-admin/models"
	"sui-admin/pkg/e"
)

// func CheckAuth(username string) (account models.User, isExist bool) {
// 	db.Select("id,username,avatar,password").Where(models.User{Username: username}).First(&account)
// 	if account.Model.ID > 0 {
// 		//db.Select("username,avatar").Where("Id=?", account.ID).First(&account)
// 		return account, true
// 	} else {
// 		return account, false
// 	}
// }

func GetUserByUsername(username string) (*models.User, error) {
	var user models.User
	// err := db.Where("username = ? and status=1 and deleted_at is null", username).First(&user).Error
	// if err != nil {
	// 	return nil, err
	// }
	err := db.Where("username = ? AND deleted_at IS NULL", username).First(&user).Error
	if err != nil {
		return nil, e.ErrUserNotFound // 用户不存在
	}
	if user.Status != 1 {
		return nil, e.ErrUserDisabled
	}
	return &user, nil
}

//

// const (
// 	loginFailPrefix = "login_fail:"
// 	loginFailTTL    = 30 * time.Minute
// 	LoginFailLimit  = 3
// )

// // GetLoginFailCount 获取当前失败次数
// func GetLoginFailCount(username string) int {
// 	val, ok := cache.Get(loginFailPrefix + username)
// 	if !ok {
// 		return 0
// 	}
// 	count, _ := strconv.Atoi(val)
// 	return count
// }

// // IncrLoginFailCount 失败次数 +1，返回自增后的值
// func IncrLoginFailCount(username string) int {
// 	return cache.Incr(loginFailPrefix+username, loginFailTTL)
// }

// // ClearLoginFailCount 登录成功后清零
// func ClearLoginFailCount(username string) {
// 	cache.Delete(loginFailPrefix + username)
// }
