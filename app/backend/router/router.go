package router

import (
	"io"

	"fnc/core"
	"fnc/module/auth"
	"fnc/module/health"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humagin"
	"github.com/gin-gonic/gin"
)

func LoadRouter() (huma.API, *gin.Engine) {
	gin.SetMode(gin.ReleaseMode)
	gin.DefaultWriter = io.Discard

	engine := gin.Default()
	engine.Use(gin.Recovery())

	config := huma.DefaultConfig(core.Env.App.Name, core.Env.App.Version)
	config.CreateHooks = nil
	config.DocsRenderer = huma.DocsRendererScalar

	app := humagin.New(engine, config)

	health.RegisterRoute(app)
	auth.RegisterRoute(app, core.Env.User.Email, core.Env.User.Password)

	return app, engine
}
