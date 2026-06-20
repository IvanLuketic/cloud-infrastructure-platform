package config

import (
    "os"
    "strconv"
)

type Config struct {
    ServerPort   string
    DBHost       string
    DBPort       string
    DBUser       string
    DBPassword   string
    DBName       string
    RedisHost    string
    RedisPort    string
    JWTSecret    string
    JWTExpiry    int
    AWSRegion    string
    AWSAccessKey string
    AWSSecretKey string
}

func LoadConfig() *Config {
    return &Config{
        ServerPort:   getEnv("SERVER_PORT", "8080"),
        DBHost:       getEnv("DB_HOST", "localhost"),
        DBPort:       getEnv("DB_PORT", "5433"),        // NOVI PORT
        DBUser:       getEnv("DB_USER", "cloudops"),
        DBPassword:   getEnv("DB_PASSWORD", "cloudops123"),
        DBName:       getEnv("DB_NAME", "cloudops"),
        RedisHost:    getEnv("REDIS_HOST", "localhost"),
        RedisPort:    getEnv("REDIS_PORT", "6379"),
        JWTSecret:    getEnv("JWT_SECRET", "your-secret-key-change-in-production"),
        JWTExpiry:    getEnvAsInt("JWT_EXPIRY", 24),
        AWSRegion:    getEnv("AWS_REGION", "eu-central-1"),
        AWSAccessKey: getEnv("AWS_ACCESS_KEY_ID", ""),
        AWSSecretKey: getEnv("AWS_SECRET_ACCESS_KEY", ""),
    }
}

func getEnv(key, defaultValue string) string {
    if value := os.Getenv(key); value != "" {
        return value
    }
    return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
    if value := os.Getenv(key); value != "" {
        if intVal, err := strconv.Atoi(value); err == nil {
            return intVal
        }
    }
    return defaultValue
}