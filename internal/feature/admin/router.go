package admin

import (
	"github.com/gin-gonic/gin"

	adminauth "cgin/internal/feature/admin/auth"
	adminuser "cgin/internal/feature/admin/user"
	"cgin/internal/middleware"
)

// Handlers 聚合管理端各业务特性的 HTTP 处理器。
type Handlers struct {
	Auth *adminauth.Handler
	User *adminuser.Handler
}

// RegisterRoutes 将管理端所有业务特性的路由挂载至管理端路由器（如 /v1）。
func RegisterRoutes(v1 *gin.RouterGroup, h Handlers, mw *middleware.Middleware) {
	adminauth.RegisterRoutes(v1, h.Auth, mw)
	adminuser.RegisterRoutes(v1, h.User, mw)
}
