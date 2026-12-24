package main

import (
	"log"

	"video_feed_system/internal/config"
	"video_feed_system/internal/handler"
	"video_feed_system/internal/middleware"
	"video_feed_system/internal/model"
	"video_feed_system/internal/repository"
	"video_feed_system/internal/service"
	database "video_feed_system/pkg"

	"github.com/gin-gonic/gin"
)

func main() {
	// 1. 读取配置
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}

	// 2. 初始化中间件（函数名按你 pkg 里实际写的改）
	db, err := database.NewMySQL(cfg.Database)
	if err != nil {
		log.Fatalf("connect db: %v", err)
	}
	sqlDB, _ := db.DB()
	defer sqlDB.Close()

	log.Println("MySQL connected!")
	if err := db.AutoMigrate(&model.Account{}, &model.Video{}, &model.Follow{}); err != nil {
		log.Fatalf("auto migrate: %v", err)
	}
	// 3. 从底层往上组装三层（每多一个模块，照着加三行）
	AccountRepo := repository.NewAccountRepository(db)
	AccountSvc := service.NewAccountService(AccountRepo, cfg.JWT.Secret)
	AccountHandler := handler.NewAccountHandler(AccountSvc)
	// 组装 Video 三层（紧跟在 Account 三层下面）
	videoRepo := repository.NewVideoRepository(db)
	videoSvc := service.NewVideoService(videoRepo)
	videoHandler := handler.NewVideoHandler(videoSvc)

	followRepo := repository.NewFollowRepository(db)
	followSvc := service.NewFollowService(followRepo, AccountRepo)
	followHandler := handler.NewFollowHandler(followSvc)

	// 4. 注册路由并启动服务
	r := gin.Default()
	api := r.Group("/api/v1")
	{
		api.POST("/register", AccountHandler.Register)
		api.POST("/login", AccountHandler.Login)
		api.GET("/videos/list", videoHandler.List)
		auth := api.Group("")
		auth.Use(middleware.Auth(cfg.JWT.Secret))
		{
			auth.GET("/me", AccountHandler.Me)
			auth.POST("/videos/publish", videoHandler.Publish)

			//follow
			auth.POST("/follows/:vlogger_id", followHandler.Follow)
			auth.DELETE("/follows/:vlogger_id", followHandler.UnFollow)
			auth.GET("/follows/following", followHandler.ListFollowing)
			auth.GET("/follows/followers", followHandler.ListFollowers)
			auth.GET("/follows/counts", followHandler.GetCounts)

		}

	}

	if err := r.Run(":8080"); err != nil {
		log.Fatalf("启动服务失败: %v", err)
	}
}
