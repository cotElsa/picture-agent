package main

import (
	"ecommerce-agent-backend/controllers"
	"ecommerce-agent-backend/models"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"log"
)

func main() {
	// 1. 连接数据库
	dsn := "host=localhost user=postgres password=yourpassword dbname=ecommerce_agent port=5432 sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// 自动迁移 Schema
	db.AutoMigrate(&models.LayoutTemplate{})

	// 2. 初始化控制器
	genCtrl := &controllers.GenerateController{DB: db}

	// 3. 配置路由
	r := gin.Default()
	
	// 允许跨域 (简单开发模式)
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	api := r.Group("/api")
	{
		api.POST("/generate", genCtrl.HandleGenerate)
	}

	r.Run(":8080")
}