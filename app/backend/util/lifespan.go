package util

import (
	"fnc/core/config"
	"fnc/core/logger"
	"fnc/db"
)

func Lifespan() {
	config.LoadEnv()
	db.LoadDB()
	logger.LoadLogger()
}
