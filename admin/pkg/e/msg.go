package e

import "errors"

var MsgFlags = map[int]string{
	SUCCESS:                        "ok",
	ERROR:                          "fail",
	INVALID_PARAMS:                 "请求参数错误",
	ERROR_EXIST_TAG:                "已存在该标签名称",
	ERROR_NOT_EXIST_TAG:            "该标签不存在",
	ERROR_NOT_EXIST_ARTICLE:        "该文章不存在",
	ERROR_AUTH_CHECK_TOKEN_FAIL:    "Token鉴权失败",
	ERROR_AUTH_CHECK_TOKEN_TIMEOUT: "Token已超时",
	ERROR_AUTH_TOKEN:               "Token生成失败",
	ERROR_AUTH:                     "Token错误",
	ERROR_PASSWORD_CHANGE_REQUIRED: "必须先修改临时密码",
	ERROR_CAPTCHA_REQUIRED:         "请输入验证码",
	ERROR_CAPTCHA_INVALID:          "验证码错误或已过期",
}

func GetMsg(code int) string {
	msg, ok := MsgFlags[code]
	if ok {
		return msg
	}

	return MsgFlags[ERROR]
}

var (
	ErrUserNotFound = errors.New("用户名或密码错误") // 故意模糊，防枚举
	ErrUserDisabled = errors.New("账号已被禁用，请联系管理员")
	ErrUserDeleted  = errors.New("账号不存在")

	ErrPasswordWrong = errors.New("当前密码错误")
	ErrPasswordSame  = errors.New("新密码不能与当前密码相同")

	ErrPermissionDenied = errors.New("permission denied,暂无权限")

	ErrCaptchaRequired = errors.New("captcha required")
	ErrCaptchaInvalid  = errors.New("验证码错误或已过期")

	ErrMenuNotFound    = errors.New("菜单不存在")
	ErrMenuHasChildren = errors.New("存在子菜单，请先删除子菜单")
	ErrMenuTitleExists = errors.New("菜单标题已存在")

	ErrTenantNotFound       = errors.New("租户不存在")
	ErrTenantIdExists       = errors.New("租户ID已存在")
	ErrTenantStatusConflict = errors.New("租户状态已变更，请刷新后重试")

	ErrParamsInvalid = errors.New("参数不合法")

	ErrApiKeyNotFound       = errors.New("API Key不存在")
	ErrApiKeyAlreadyRevoked = errors.New("API Key已被吊销")
	ErrApiKeyNotRevoked     = errors.New("仅可删除已吊销的API Key")
)
