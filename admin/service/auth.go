package service

import (
	"errors"
	"sui-admin/pkg/e"
	"sui-admin/pkg/password"
	"sui-admin/repository"
	"sui-admin/utils/cache"

	"github.com/mojocn/base64Captcha"
)

func CheckAuth(username, plainPassword string) (int, string, string, string, bool, string, error) {
	user, err := repository.GetUserByUsername(username)
	if err != nil {
		if errors.Is(err, e.ErrUserDisabled) {
			return 0, "", "", "", false, "", err // 禁用错误直接透传
		}
		// 用户不存在时也走 bcrypt 比对流程（防时序攻击）
		password.CompareDummy(plainPassword)
		return 0, username, "", "", false, "", e.ErrUserNotFound
	}
	changeRequired, err := password.Verify(user.Password, plainPassword)
	if err != nil {
		return 0, user.Username, user.Avatar, user.Nickname, false, "", e.ErrUserNotFound
	}

	return user.Model.ID, user.Username, user.Avatar, user.Nickname, changeRequired, password.SessionVersion(user.Password), nil
}

var captchaStore = &cache.CaptchaStore{}

// 数字验证码：宽80 高240... 按需调整参数（高度/宽度/位数/噪点等）
var captchaDriver = base64Captcha.NewDriverDigit(80, 240, 5, 0.7, 80)

// GenerateCaptcha 生成图形验证码，返回 id 和 base64 图片
func GenerateCaptcha() (id string, b64Img string, err error) {
	c := base64Captcha.NewCaptcha(captchaDriver, captchaStore)
	id, b64Img, _, err = c.Generate()
	return
}

// VerifyCaptcha 校验验证码，无论成功失败都会销毁（防重放/防爆破同一个验证码）
func VerifyCaptcha(captchaId, captchaCode string) bool {
	if captchaId == "" || captchaCode == "" {
		return false
	}
	return captchaStore.Verify(captchaId, captchaCode, true)
}
