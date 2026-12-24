package main

import (
	"fmt"
	"net/http"

	"lentera/core"
	"lentera/util"
	"lentera/util/log"
)

func main() {
	util.Lifespan()

	_, engine := core.LoadRouter()
	portAddr := fmt.Sprintf(":%d", core.Env.App.Port)

	log.Logger.Info(fmt.Sprintf("Application running at http://localhost%s", portAddr))

	http.ListenAndServe(portAddr, engine)
}
