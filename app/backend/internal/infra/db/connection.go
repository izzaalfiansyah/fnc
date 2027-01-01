package db

import (
	"fmt"

	"fnc/internal/core/config"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var Client *gorm.DB

func LoadDB() {
	var err error

	dsn := fmt.Sprintf("postgres://%s:%s@%s:%d/%s", config.DB.User, config.DB.Password, config.DB.Host, config.DB.Port, config.DB.Name)
	Client, err = gorm.Open(postgres.New(postgres.Config{
		DSN: dsn,
	}), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})

	if err == nil {
		fmt.Println("Database connected")
	} else {
		fmt.Println("Failed to connect database", err.Error())
	}
}
