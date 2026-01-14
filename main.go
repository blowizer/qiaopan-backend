package main

import (
	"fmt"
	"log"

	"qiaopan/backend/blockchain"
	"qiaopan/backend/config"
	"qiaopan/backend/database"
	"qiaopan/backend/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	// 加载配置
	config.LoadConfig()

	// 初始化数据库
	database.InitDB()

	// 初始化区块链
	blockchain.InitBlockchain()
	log.Println("区块链初始化完成")

	// 设置 Gin 模式
	if config.Config.Log.Level == "debug" {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	// 创建 Gin 引擎
	r := gin.Default()

	// 设置路由（CORS 中间件在路由中设置）
	routes.SetupRoutes(r)

	// 启动服务器
	addr := fmt.Sprintf("%s:%s", config.Config.Server.Host, config.Config.Server.Port)
	log.Printf("服务器启动在 %s", addr)
	log.Printf("API 文档: http://%s/api", addr)
	
	if err := r.Run(addr); err != nil {
		log.Fatalf("服务器启动失败: %v", err)
	}
}

