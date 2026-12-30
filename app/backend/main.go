package main

import (
	"fmt"
	"net/http"

	"fnc/core"
	"fnc/router"
	"fnc/util"
	"fnc/util/log"
)

func main() {
	util.Lifespan()

	_, engine := router.LoadRouter()
	portAddr := fmt.Sprintf(":%d", core.Env.App.Port)

	log.Logger.Info(fmt.Sprintf("Application running at http://localhost%s", portAddr))

	http.ListenAndServe(portAddr, engine)
}
