package util

import (
	"fnc/core"
	"fnc/db"
	"fnc/util/log"
)

func Lifespan() {
	core.LoadEnv()
	db.LoadDB()
	log.LoadLogger()

	if core.IsDevelopment() {
		db.MigrateDB(db.Client)
	}
}
