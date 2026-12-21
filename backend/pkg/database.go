package database

import (
	"fmt"
	"video_feed_system/internal/config"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// 拿着配置去连 MySQL，并把连好后的 GORM 操作句柄
func NewMySQL(cfg config.DatabaseConfig) (*gorm.DB, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.DBName,
	)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	return db, nil
}
