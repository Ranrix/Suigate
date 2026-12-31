package models

// type Auth struct {
// 	ID       int    `gorm:"primary_key" json:"id"`
// 	Username string `json:"username"`
// 	Password string `json:"password"`
// 	Avatar   string `json:"avatar"`
// }

//	func CheckAuth(username, password string) (int, bool, string, string) {
//		//var auth Auth
//		var account User
//		db.Select("id,username,avatar").Where(User{Username: username, Password: password}).First(&account)
//		fmt.Println("account:", account)
//		if account.ID > 0 {
//			//db.Select("username,avatar").Where("Id=?", account.ID).First(&account)
//			return account.ID, true, account.Username, account.Avatar
//		} else {
//			return account.ID, false, account.Username, account.Avatar
//		}
//	}
type LoginInput struct {
	Username    string
	Password    string
	CaptchaId   string
	CaptchaCode string
}

type LoginResult struct {
	Token string
	User  User
	// NeedCaptcha bool // 提示前端本次失败后是否需要在下一次请求带上验证码
}
