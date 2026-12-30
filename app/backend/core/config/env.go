package config

import (
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type app struct {
	Name    string
	Version string
	Port    int
	Env     string
}

type log struct {
	Level slog.Leveler
}

type user struct {
	Email    string
	Password string
}

type db struct {
	Host     string
	Port     int
	User     string
	Password string
	Name     string
}

type EnvConfig struct {
	App  app
	Log  log
	User user
	DB   db
}

var (
	App  app
	Log  log
	DB   db
	User user
)

func setStringEnv(key string, target *string) {
	if value := os.Getenv(key); value != "" {
		*target = value
	}
}

func setIntEnv(key string, target *int) {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			*target = intValue
		}
	}
}

func setLogLevelEnv(key string, target *slog.Leveler) {
	switch value := os.Getenv(key); strings.ToLower(value) {
	case "debug":
		*target = slog.LevelDebug
	case "info":
		*target = slog.LevelInfo
	case "warn", "warning":
		*target = slog.LevelWarn
	case "error":
		*target = slog.LevelError
	default:
		*target = slog.LevelInfo
	}
}

func LoadEnv() {
	if err := godotenv.Load(); err == nil {
		fmt.Println(".env file loaded")
	} else {
		fmt.Println(".env file not found")
	}

	setStringEnv("APP_NAME", &App.Name)
	setStringEnv("APP_VERSION", &App.Version)
	setStringEnv("APP_ENV", &App.Env)
	setIntEnv("APP_PORT", &App.Port)

	setLogLevelEnv("LOG_LEVEL", &Log.Level)

	setStringEnv("USER_EMAIL", &User.Email)
	setStringEnv("USER_PASSWORD", &User.Password)

	setStringEnv("DB_HOST", &DB.Host)
	setIntEnv("DB_PORT", &DB.Port)
	setStringEnv("DB_USER", &DB.User)
	setStringEnv("DB_PASSWORD", &DB.Password)
	setStringEnv("DB_NAME", &DB.Name)
}

func IsDevelopment() bool {
	return !strings.Contains(App.Env, "prod")
}
