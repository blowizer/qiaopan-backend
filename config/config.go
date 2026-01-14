package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

var Config *AppConfig

type AppConfig struct {
	Server ServerConfig
	DB     DBConfig
	JWT    JWTConfig
	Log    LogConfig
	CORS   CORSConfig
}

type ServerConfig struct {
	Host string
	Port string
}

type DBConfig struct {
	Type     string
	Host     string
	Port     string
	User     string
	Password string
	Name     string
	File     string
}

type JWTConfig struct {
	Secret      string
	ExpireHours int
}

type LogConfig struct {
	Level string
}

type CORSConfig struct {
	AllowOrigins string
}

func LoadConfig() {
	// 加载 .env 文件（如果存在）
	_ = godotenv.Load()

	Config = &AppConfig{
		Server: ServerConfig{
			Host: getEnv("SERVER_HOST", "0.0.0.0"),
			Port: getEnv("SERVER_PORT", "8081"),
		},
		DB: DBConfig{
			Type:     getEnv("DB_TYPE", "˚¬"),
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "5432"),
			User:     getEnv("DB_USER", "qiaopan"),
			Password: getEnv("DB_PASSWORD", ""),
			Name:     getEnv("DB_NAME", "qiaopan"),
			File:     getEnv("DB_FILE", "./data/qiaopan.db"),
		},
		JWT: JWTConfig{
			Secret:      getEnv("JWT_SECRET", "qiaopan-secret-key-change-in-production"),
			ExpireHours: getEnvAsInt("JWT_EXPIRE_HOURS", 24),
		},
		Log: LogConfig{
			Level: getEnv("LOG_LEVEL", "info"),
		},
		CORS: CORSConfig{
			AllowOrigins: getEnv("CORS_ALLOW_ORIGINS", "http://localhost:3000"),
		},
	}

	log.Println("配置加载完成")
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

