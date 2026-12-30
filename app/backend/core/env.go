package core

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

var Env EnvConfig = EnvConfig{
	App: app{
		Name:    "FNC",
		Version: "0.1.0",
		Port:    8000,
	},
	Log: log{
		Level: slog.LevelInfo,
	},
}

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

	setStringEnv("APP_NAME", &Env.App.Name)
	setStringEnv("APP_VERSION", &Env.App.Version)
	setStringEnv("APP_ENV", &Env.App.Env)
	setIntEnv("APP_PORT", &Env.App.Port)

	setLogLevelEnv("LOG_LEVEL", &Env.Log.Level)

	setStringEnv("USER_EMAIL", &Env.User.Email)
	setStringEnv("USER_PASSWORD", &Env.User.Password)

	setStringEnv("DB_HOST", &Env.DB.Host)
	setIntEnv("DB_PORT", &Env.DB.Port)
	setStringEnv("DB_USER", &Env.DB.User)
	setStringEnv("DB_PASSWORD", &Env.DB.Password)
	setStringEnv("DB_NAME", &Env.DB.Name)
}

func IsDevelopment() bool {
	return !strings.Contains(Env.App.Env, "prod")
}
