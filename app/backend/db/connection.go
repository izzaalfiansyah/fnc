package db

import (
	"fmt"

	"fnc/core"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var Client *gorm.DB

func LoadDB() {
	var err error

	dsn := fmt.Sprintf("postgres://%s:%s@%s:%d/%s", core.Env.DB.User, core.Env.DB.Password, core.Env.DB.Host, core.Env.DB.Port, core.Env.DB.Name)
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
