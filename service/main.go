package main

import (
	"go-web/controller"
	"go-web/database"
	"go-web/middleware"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	// 初始化数据库
	database.InitDB()

	// 创建 Gin 路由
	r := gin.Default()

	// 使用 CORS 中间件
	r.Use(middleware.CORSMiddleware())

	// 公开路由
	public := r.Group("/api")
	{
		public.GET("/health", func(c *gin.Context) {
			c.JSON(200, gin.H{"message": "Server is running"})
		})
		public.POST("/register", controller.Register)
		public.POST("/login", controller.Login)
	}

	// 需要认证的路由
	protected := r.Group("/api")
	protected.Use(middleware.AuthMiddleware())
	{
		protected.GET("/me", controller.GetCurrentUser)
		protected.POST("/chat", controller.Chat)
	}

	// 启动服务器
	log.Println("Server starting on :8080...")
	if err := r.Run(":8080"); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
