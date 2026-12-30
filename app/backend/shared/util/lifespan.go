package util

import (
	"fnc/core/config"
	"fnc/core/logger"
	"fnc/infra/db"
)

func Lifespan() {
	config.LoadEnv()
	db.LoadDB()
	logger.LoadLogger()
}
