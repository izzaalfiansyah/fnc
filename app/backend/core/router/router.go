package router

import (
	"io"

	"fnc/core/config"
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

	cfg := huma.DefaultConfig(config.App.Name, config.App.Version)
	cfg.CreateHooks = nil
	cfg.DocsRenderer = huma.DocsRendererScalar

	app := humagin.New(engine, cfg)

	health.RegisterRoute(app)
	auth.RegisterRoute(app)

	return app, engine
}
