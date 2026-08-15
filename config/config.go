package config

import (
	"log"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

// AppConfigStruct holds all the configuration values
type AppConfigStruct struct {
	ServerPort string

	DBHost         string
	DBPort         string
	DBUser         string
	DBPassword     string
	DBName         string
	DBMaxOpenConns int
	DBMaxIdleConns int

	WorkerPoolSize int
	QueueMaxSize   int

	BatchSize      int
	BatchTimeoutMs time.Duration
}

// AppConfig is the global configuration instance
var AppConfig AppConfigStruct

// LoadConfig loads the environment variables from .env file (if exists) and populates AppConfig
func LoadConfig() {
	// Attempt to load .env file
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found or error reading it, relying on environment variables")
	}

	AppConfig = AppConfigStruct{
		ServerPort:     getEnv("SERVER_PORT", "8080"),
		DBHost:         getEnv("DB_HOST", "localhost"),
		DBPort:         getEnv("DB_PORT", "5432"),
		DBUser:         getEnv("DB_USER", "postgres"),
		DBPassword:     getEnv("DB_PASSWORD", "postgres"),
		DBName:         getEnv("DB_NAME", "process_request"),
		DBMaxOpenConns: getEnvAsInt("DB_MAX_OPEN_CONNS", 25),
		DBMaxIdleConns: getEnvAsInt("DB_MAX_IDLE_CONNS", 25),
		WorkerPoolSize: getEnvAsInt("WORKER_POOL_SIZE", 100),
		QueueMaxSize:   getEnvAsInt("QUEUE_MAX_SIZE", 10000),
		BatchSize:      getEnvAsInt("BATCH_SIZE", 500),
		BatchTimeoutMs: time.Duration(getEnvAsInt("BATCH_TIMEOUT_MS", 500)) * time.Millisecond,
	}
}

// getEnv gets an environment variable or returns a fallback value
func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}

// getEnvAsInt gets an environment variable as an integer or returns a fallback value
func getEnvAsInt(name string, fallback int) int {
	valueStr := getEnv(name, "")
	if value, err := strconv.Atoi(valueStr); err == nil {
		return value
	}
	return fallback
}
