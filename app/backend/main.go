package main

import (
	"fmt"
	"net/http"

	"fnc/internal/core/config"
	"fnc/internal/core/logger"
	"fnc/internal/core/router"
	"fnc/internal/shared/util"
)

func main() {
	util.Lifespan()

	_, engine := router.LoadRouter()
	portAddr := fmt.Sprintf(":%d", config.App.Port)

	logger.Info(fmt.Sprintf("Application running at http://localhost%s", portAddr))

	http.ListenAndServe(portAddr, engine)
}
