package router

import (
	"net/http"

	"iot_hub/internal/auth"
	"iot_hub/internal/handler"
	"iot_hub/internal/service"

	"github.com/gin-gonic/gin"
)

func SetupRouter(
	authHandler *handler.AuthHandler,
	toiletHandler *handler.ToiletHandler,
	deviceHandler *handler.DeviceHandler,
	wsHub *handler.WSHub,
	toiletService *service.ToiletService,
) *gin.Engine {
	r := gin.Default()

	// 跨域 CORS 支持
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE, PATCH")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	})

	// 健康检查
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "message": "IoT Hub Service is healthy!"})
	})

	// WebSocket 实时长连接
	r.GET("/ws/v1/live", wsHub.HandleWS)

	// RESTful API 路由组
	api := r.Group("/api/v1")
	{
		// 1. 认证路由 (公开无需 Token)
		authGroup := api.Group("/auth")
		{
			authGroup.POST("/login", authHandler.Login)
			authGroup.POST("/register", authHandler.Register)
			authGroup.GET("/me", auth.JWTAuthMiddleware(), authHandler.GetMe)
		}

		// 2. 受 JWT 保护的业务 API
		protected := api.Group("")
		protected.Use(auth.JWTAuthMiddleware())
		{
			// 如厕监控与健康分析
			toilet := protected.Group("/toilet")
			{
				toilet.GET("/realtime", toiletHandler.GetRealtime)
				toilet.GET("/records", toiletHandler.GetRecords)
				toilet.PUT("/records/:id", toiletHandler.UpdateRecord)
				toilet.DELETE("/records/:id", toiletHandler.DeleteRecord)
				toilet.GET("/statistics", toiletHandler.GetStatistics)
				toilet.POST("/simulate", toiletHandler.Simulate)
			}

			// 物联网设备管理
			devices := protected.Group("/devices")
			{
				devices.GET("", deviceHandler.ListDevices)
				devices.GET("/:id", deviceHandler.GetDevice)
				devices.POST("", deviceHandler.SaveDevice)
				devices.DELETE("/:id", deviceHandler.DeleteDevice)
				devices.GET("/:id/logs", deviceHandler.GetDeviceLogs)
			}

			// 算法参数与系统配置
			configGroup := protected.Group("/config")
			{
				configGroup.GET("/algorithm", deviceHandler.GetAlgorithmConfig)
				configGroup.PUT("/algorithm", deviceHandler.UpdateAlgorithmConfig)
			}
		}
	}

	return r
}
