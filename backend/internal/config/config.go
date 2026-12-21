package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

type Config struct {
	Server   ServerConfig   `mapstructure:"server"`
	Database DatabaseConfig `mapstructure:"database"`
	Redis    RedisConfig    `mapstructure:"redis"`
	RabbitMQ RabbitMQConfig `mapstructure:"rabbitmq"`
	JWT      JWTConfig      `mapstructure:"jwt"`
}

type ServerConfig struct {
	Port int `mapstructure:"port"`
}

type DatabaseConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
	DBName   string `mapstructure:"dbname"`
}

type RedisConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
}

type RabbitMQConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Username string `mapstructure:"username"`
	Password string `mapstructure:"password"`
}

type JWTConfig struct {
	Secret string `mapstructure:"secret"`
}

// 把项目的配置读出来，组装成一个 *Config 结构体返回
func Load() (*Config, error) {
	// 分别尝试当前目录和上一级目录的 .env，避免第一个找不到就提前返回
	_ = godotenv.Load(".env")
	_ = godotenv.Load("../.env")

	path := os.Getenv("CONFIG_PATH")
	if path == "" {
		path = "configs/config.yaml"
	}

	v := viper.New()
	v.SetConfigFile(path)
	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("读取配置文件失败: %w", err)
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("解析配置失败: %w", err)
	}

	// 用环境变量（含 .env）覆盖敏感项
	if val := os.Getenv("MYSQL_ROOT_PASSWORD"); val != "" {
		cfg.Database.Password = val
	}
	if val := os.Getenv("MYSQL_DATABASE"); val != "" {
		cfg.Database.DBName = val
	}
	if val := os.Getenv("REDIS_PASSWORD"); val != "" {
		cfg.Redis.Password = val
	}
	if val := os.Getenv("RABBITMQ_USER"); val != "" {
		cfg.RabbitMQ.Username = val
	}
	if val := os.Getenv("RABBITMQ_PASS"); val != "" {
		cfg.RabbitMQ.Password = val
	}
	if val := os.Getenv("JWT_SECRET"); val != "" {
		cfg.JWT.Secret = val
	}

	return &cfg, nil
}
