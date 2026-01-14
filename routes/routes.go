package routes

import (
	"qiaopan/backend/handlers"
	"qiaopan/backend/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	// 添加 CORS 中间件
	r.Use(middleware.CORSMiddleware())

	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"code":    200,
			"message": "ok",
			"data":    nil,
		})
	})

	// API 路由组
	api := r.Group("/api")
	{
		// 认证相关（不需要认证）
		auth := api.Group("/auth")
		{
			auth.POST("/login", handlers.Login)
			auth.POST("/register", handlers.Register)
		}

		// 需要认证的路由
		authorized := api.Group("")
		authorized.Use(middleware.AuthMiddleware())
		{
			// 用户相关
			user := authorized.Group("/user")
			{
				user.GET("/info", handlers.GetUserInfo)
				user.PUT("/info", handlers.UpdateUserInfo)
			}

			// 区块链相关
			blockchain := authorized.Group("/blockchain")
			{
				blockchain.GET("/traceability/:id", handlers.GetTraceability)
				blockchain.GET("/verify/:hash", handlers.VerifyHash)
				blockchain.GET("/info", handlers.GetBlockchainInfo)
			}

			//合约相关（后续实现）
			contracts := authorized.Group("/contracts")
			{
				contracts.GET("", handlers.GetContracts)
				contracts.POST("", handlers.CreateContract)
			}

			//产品相关（后续实现）
			products := authorized.Group("/products")
			{
				products.GET("", handlers.GetProducts)
				products.POST("", handlers.CreateProduct)
			}
		}
	}
}

