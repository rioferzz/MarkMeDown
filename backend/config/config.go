package config

import "os"

type Config struct {
ServerPort string
DBUser     string
DBPassword string
DBHost     string
DBPort     string
DBName     string
JWTSecret  string
}

func Load() *Config {
return &Config{
ServerPort: getEnv("SERVER_PORT", "8080"),
DBUser:     getEnv("DB_USER", "markmedown"),
DBPassword: getEnv("DB_PASSWORD", "secret"),
DBHost:     getEnv("DB_HOST", "db"),
DBPort:     getEnv("DB_PORT", "3306"),
DBName:     getEnv("DB_NAME", "markmedown"),
JWTSecret:  getEnv("JWT_SECRET", "super-secret-key"),
}
}

func getEnv(key, fallback string) string {
if value, ok := os.LookupEnv(key); ok {
return value
}
return fallback
}