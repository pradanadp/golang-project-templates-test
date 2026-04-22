package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type AppConfig struct {
	Port string
}

type DBConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
}

func LoadConfig() (AppConfig, DBConfig) {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	appConfig := AppConfig{
		Port: getEnv("APP_PORT", "8080"),
	}

	dbConfig := DBConfig{
		Host:     getEnv("DB_HOST", ""),
		Port:     getEnv("DB_PORT", ""),
		User:     getEnv("DB_USER", ""),
		Password: getEnv("DB_PASSWORD", ""),
		Name:     getEnv("DB_NAME", ""),
	}

	validateConfig(appConfig, dbConfig)

	return appConfig, dbConfig
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

func validateConfig(appConfig AppConfig, dbConfig DBConfig) {
	if appConfig.Port == "" {
		log.Fatal("APP_PORT is required")
	}
	if dbConfig.Host == "" || dbConfig.Port == "" || dbConfig.User == "" || dbConfig.Password == "" || dbConfig.Name == "" {
		log.Fatal("Database configuration is incomplete")
	}
}
