package router

import (
	"communicate_room/serve/internal/handler"

	"communicate_room/serve/internal/util/middleware"

	"github.com/gin-gonic/gin"
)

// InitRouter 初始化 Gin 路由。
// 注意：不在此函数内启动服务，由 main.go 统一调用 r.Run。
func InitRouter() *gin.Engine {
	r := gin.Default()
	r.Use(middleware.Logger())
	r.Use(middleware.Cors())
	// 适配 net/http 风格的 WsHandler 到 Gin Handler
	r.GET("/ws", handler.WsHandler)
	return r
}
