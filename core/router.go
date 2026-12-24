package core

import (
	"io"

	"lentera/module/auth"
	"lentera/module/health"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humagin"
	"github.com/gin-gonic/gin"
)

func LoadRouter() (huma.API, *gin.Engine) {
	gin.SetMode(gin.ReleaseMode)
	gin.DefaultWriter = io.Discard

	engine := gin.Default()
	engine.Use(gin.Recovery())

	config := huma.DefaultConfig(Env.App.Name, Env.App.Version)
	config.CreateHooks = nil
	config.DocsRenderer = huma.DocsRendererScalar

	app := humagin.New(engine, config)

	health.RegisterRoute(app)
	auth.RegisterRoute(app, Env.User.Email, Env.User.Password)

	return app, engine
}
