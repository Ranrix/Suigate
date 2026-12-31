package router

import (
	"sui-admin/api"
	"sui-admin/middleware"
	"sui-admin/middleware/gcors"
	"sui-admin/pkg/setting"
	"time"

	v1 "sui-admin/api/v1"
	jwt "sui-admin/middleware"

	"github.com/gin-gonic/gin"
)

func InitRouter() *gin.Engine {

	r := gin.New()
	r.SetTrustedProxies([]string{"127.0.0.1"})
	r.Use(middleware.Logger())
	r.Use(gin.Recovery())
	r.Use(gcors.Cors())

	gin.SetMode(setting.RunMode)
	r.POST("/auth", middleware.RateLimit("login", 20, 5*time.Minute), api.GetAuth)
	r.GET("/auth/captcha", middleware.RateLimit("captcha", 60, time.Minute), api.GetCaptcha)

	apiv := r.Group("/api")
	apiv.Use(jwt.JWT())
	{
		apiv.GET("/dashboard", v1.GetDashboard) //首页看板
		apiv.GET("/dashboard/operations", v1.GetOperationsDashboard)

		apiv.GET("/users/list", jwt.RequirePermission("system:user:list"), v1.GetNewUserList)
		apiv.POST("/users/add", jwt.RequirePermission("system:user:add"), v1.AddUser)
		apiv.PUT("/users/:id", jwt.RequirePermission("system:user:edit"), v1.UpdateUser)
		apiv.DELETE("/users/:id", jwt.RequirePermission("system:user:delete"), v1.DeleteUser)
		apiv.PUT("/users/:id/resetpwd", jwt.RequirePermission("system:user:resetpwd"), v1.ResetPassword)
		apiv.GET("/users/dict", jwt.RequirePermission("system:user:list"), v1.GetUserDict)
		apiv.POST("/auth/change-password", v1.ChangePassword) //更改密码
		apiv.GET("/users/check-username", jwt.RequirePermission("system:user:add"), v1.CheckUsername)
		apiv.PUT("/users/avatar", jwt.RequirePermission("system:user:edit"), v1.UpdateAvatarHandler)

		apiv.GET("/roles/list", jwt.RequirePermission("system:role:list"), v1.GetRoleList)
		apiv.GET("/roles/:id", jwt.RequirePermission("system:role:list"), v1.GetRoleByID)
		apiv.POST("/roles/add", jwt.RequirePermission("system:role:add"), v1.AddRole)
		apiv.PUT("/roles/:id", jwt.RequirePermission("system:role:edit"), v1.UpdateRole)
		apiv.DELETE("/roles/:id", jwt.RequirePermission("system:role:delete"), v1.DeleteRole)
		apiv.POST("/roles/:id/menu", jwt.RequirePermission("system:role:assign"), v1.SaveRoleMenus)
		apiv.GET("/roles/:id/menus", jwt.RequirePermission("system:role:assign"), v1.GetRoleMenuIds)

		apiv.GET("/menus/list", jwt.RequirePermission("system:menu:list"), v1.GetMenuList)
		apiv.GET("/menus/alllist", jwt.RequirePermission("system:role:assign"), v1.GetAllMenus)

		apiv.GET("/menus/tree", jwt.RequirePermission("system:menu:list"), v1.GetMenuTree)
		apiv.POST("/menus/add", jwt.RequirePermission("system:menu:add"), v1.CreateMenu)
		apiv.PUT("/menus/:id", jwt.RequirePermission("system:menu:edit"), v1.UpdateMenu)
		apiv.DELETE("/menus/:id", jwt.RequirePermission("system:menu:delete"), v1.DeleteMenu)
		apiv.PATCH("/menus/:id/status", jwt.RequirePermission("system:menu:edit"), v1.UpdateMenuStatus)
		//租户接口⬇️
		apiv.GET("/tenant/list", jwt.RequireAnyPermission("system:tenant:list", "tenant:menu:list", "system:api-key:list", "apikey:menu:list"), v1.GetTenantList)
		apiv.GET("/tenant/detail/:id", jwt.RequireAnyPermission("system:tenant:list", "tenant:menu:list"), v1.GetTenantDetail)
		apiv.POST("/tenant/add", jwt.RequirePermission("system:tenant:add"), v1.AddTenant)
		apiv.PUT("/tenant/:id", jwt.RequirePermission("system:tenant:edit"), v1.UpdateTenant)
		apiv.PUT("/tenant/:id/suspend", jwt.RequireAnyPermission("system:tenant:suspend", "system:tenant:edit"), v1.SuspendTenant)
		apiv.PUT("/tenant/:id/activate", jwt.RequireAnyPermission("system:tenant:activate", "system:tenant:edit"), v1.ActivateTenant)
		apiv.DELETE("/tenant/:id", jwt.RequirePermission("system:tenant:delete"), v1.DeleteTenant)
		//api-key接口⬇️
		apiv.GET("/api-keys/list", jwt.RequireAnyPermission("system:api-key:list", "apikey:menu:list", "system:tenant:list", "tenant:menu:list"), v1.GetApiKeyList)
		apiv.POST("/api-keys/add", jwt.RequireAnyPermission("system:api-key:add", "system:tenant:add"), v1.AddApiKey)
		apiv.PUT("/api-keys/:keyHash/revoke", jwt.RequireAnyPermission("system:api-key:revoke", "system:tenant:edit"), v1.RevokeApiKey)
		apiv.DELETE("/api-keys/:keyHash", jwt.RequireAnyPermission("system:api-key:delete", "system:tenant:delete"), v1.DeleteApiKey)
		apiv.GET("/usage/report", jwt.RequirePermission("system:usage:list"), v1.GetUsageReport)
		apiv.GET("/model-prices", jwt.RequirePermission("system:model-price:list"), v1.GetModelPrices)
		apiv.POST("/model-prices", jwt.RequirePermission("system:model-price:add"), v1.AddModelPrice)
		apiv.DELETE("/model-prices", jwt.RequirePermission("system:model-price:delete"), v1.DeleteFutureModelPrice)
		apiv.GET("/providers", jwt.RequirePermission("system:provider:list"), v1.GetAIProviders)
		apiv.POST("/providers", jwt.RequirePermission("system:provider:add"), v1.AddAIProvider)
		apiv.PUT("/providers/:id", jwt.RequirePermission("system:provider:edit"), v1.UpdateAIProvider)
		apiv.DELETE("/providers/:id", jwt.RequirePermission("system:provider:delete"), v1.DeleteAIProvider)
		apiv.POST("/providers/:id/test", jwt.RequirePermission("system:provider:test"), v1.TestAIProvider)
		apiv.GET("/models", jwt.RequirePermission("system:model:list"), v1.GetAIModels)
		apiv.POST("/models", jwt.RequirePermission("system:model:add"), v1.AddAIModel)
		apiv.PUT("/models/:id", jwt.RequirePermission("system:model:edit"), v1.UpdateAIModel)
		apiv.DELETE("/models/:id", jwt.RequirePermission("system:model:delete"), v1.DeleteAIModel)
		apiv.POST("/models/:id/mappings", jwt.RequirePermission("system:model:edit"), v1.AddAIModelMapping)
		apiv.PUT("/models/:id/mappings/:mappingId", jwt.RequirePermission("system:model:edit"), v1.UpdateAIModelMapping)
		apiv.DELETE("/models/:id/mappings/:mappingId", jwt.RequirePermission("system:model:edit"), v1.DeleteAIModelMapping)
	}
	return r
}
