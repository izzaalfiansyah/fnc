package util

import (
	"fnc/core"
	"fnc/util/log"
)

func Lifespan() {
	core.LoadEnv()
	log.LoadLogger()
}
