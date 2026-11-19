package client

import (
	"github.com/gin-gonic/gin"

	clientauth "cgin/internal/feature/client/auth"
	clientmedia "cgin/internal/feature/client/media"
	clientpayment "cgin/internal/feature/client/payment"
	clientprofile "cgin/internal/feature/client/profile"
	clientrealtime "cgin/internal/feature/client/realtime"
	"cgin/internal/middleware"
)

// Handlers 聚合 client 端内各业务特性的 HTTP 处理器。
type Handlers struct {
	Auth     *clientauth.Handler
	Profile  *clientprofile.Handler
	Payment  *clientpayment.Handler
	Media    *clientmedia.Handler
	Realtime *clientrealtime.Handler
}

// RegisterRoutes 将客户端所有业务特性的路由挂载至客户端路由器（如 /v1）。
func RegisterRoutes(v1 *gin.RouterGroup, h Handlers, mw *middleware.Middleware) {
	clientauth.RegisterRoutes(v1, h.Auth, mw)
	clientprofile.RegisterRoutes(v1, h.Profile, mw)
	clientpayment.RegisterRoutes(v1, h.Payment, mw)
	clientmedia.RegisterRoutes(v1, h.Media, mw)
	clientrealtime.RegisterRoutes(v1, h.Realtime, mw)
}
