package util

import (
	"lentera/core"
	"lentera/util/log"
)

func Lifespan() {
	core.LoadEnv()
	log.LoadLogger()
}
