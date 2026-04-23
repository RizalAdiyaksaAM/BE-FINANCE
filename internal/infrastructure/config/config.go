package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Host      string
	Port      string
	DBHost    string
	DBPort    string
	DBUser    string
	DBPass    string
	DBName    string
	JwtSecret string
	JwtExpiry int64
	AesKey    string
}

var AppConfig Config

func InitConfig() {
	// Load .env
	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: .env file not found, using system env")
	}

	AppConfig = Config{
		Host:      getEnv("HOST", ""),
		Port:      getEnv("PORT", ""),
		DBHost:    getEnv("DB_HOST", ""),
		DBPort:    getEnv("DB_PORT", ""),
		DBUser:    getEnv("DB_USER", ""),
		DBPass:    getEnv("DB_PASS", ""),
		DBName:    getEnv("DB_NAME", ""),
		JwtSecret: getEnv("JWT_SECRET", ""),
		JwtExpiry: getEnvAsInt64("JWT_EXPIRY", 9999999999),
		AesKey:    getEnv("AES_KEY", ""),
	}
}

func getEnv(key, defaultVal string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultVal
}

func getEnvAsInt64(key string, defaultVal int64) int64 {
	value, exists := os.LookupEnv(key)
	if !exists || value == "" {
		return defaultVal
	}

	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return defaultVal
	}

	return parsed
}
