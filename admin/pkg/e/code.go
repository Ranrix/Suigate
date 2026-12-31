package e

const (
	SUCCESS        = 200
	ERROR          = 500
	INVALID_PARAMS = 400
	UNAUTHORIZED   = 401

	ERROR_EXIST_TAG         = 10001
	ERROR_NOT_EXIST_TAG     = 10002
	ERROR_NOT_EXIST_ARTICLE = 10003

	ERROR_AUTH_CHECK_TOKEN_FAIL    = 20001
	ERROR_AUTH_CHECK_TOKEN_TIMEOUT = 20002
	ERROR_AUTH_TOKEN               = 20003
	ERROR_AUTH                     = 20004
	ERROR_AUTH_DISABLED            = 20005
	ERROR_PASSWORD_CHANGE_REQUIRED = 20006

	ERROR_CAPTCHA_REQUIRED = 40001
	ERROR_CAPTCHA_INVALID  = 40002

	InvoiceStatusConfirmed = 2 //已开票
	SUPER                  = "super_admin"
)

const (
	ProjectDefault    = 1 //项目默认状态 即未处理状态
	ProjectConfirmed  = 2 //项目已确认
	ProjectCommission = 3 //项目已核兑
	ProjectIssue      = 9 //项目已核发
)
