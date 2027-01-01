package util

import (
	"fnc/internal/core/config"
	"fnc/internal/core/logger"
	"fnc/internal/infra/db"
)

func Lifespan() {
	config.LoadEnv()
	db.LoadDB()
	logger.LoadLogger()
}
