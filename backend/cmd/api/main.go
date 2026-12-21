package main

import (
	"fmt"
	"log"
	"net/http"

	"video_feed_system/internal/config"
	"video_feed_system/internal/infra"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("配置加载失败: %v", err)
	}

	db, err := infra.InitMySQL(cfg.Database)
	if err != nil {
		log.Fatalf("数据库初始化失败: %v", err)
	}
	sqlDB, _ := db.DB()
	defer sqlDB.Close()
	log.Printf("MySQL 连接成功: %s:%d/%s", cfg.Database.Host, cfg.Database.Port, cfg.Database.DBName)

	r := gin.Default()
	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
			"mysql":  "connected",
		})
	})

	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	log.Printf("服务启动成功，监听 %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("服务启动失败: %v", err)
	}
}
