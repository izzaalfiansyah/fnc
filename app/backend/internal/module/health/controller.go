package health

import (
	"context"
	"net/http"

	"fnc/internal/core/contract"
	"fnc/internal/shared/util/api"

	"github.com/danielgtaylor/huma/v2"
)

type HealthController struct {
	service HealthService
}

func (controller *HealthController) CheckHealth(c context.Context, _ *struct{}) (*contract.Response[contract.ResponseSuccess[*HealthResponse]], error) {
	res := controller.service.CheckHealth()
	return api.SendSuccess("Status health fetched", res), nil
}

func RegisterRoute(app huma.API) {
	tags := []string{"Health"}

	c := new(HealthController)
	r := huma.NewGroup(app, "/health")

	huma.Register(r, huma.Operation{
		Method:  http.MethodGet,
		Path:    "/",
		Tags:    tags,
		Summary: "Check Health",
	}, c.CheckHealth)
}
