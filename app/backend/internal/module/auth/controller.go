package auth

import (
	"context"
	"net/http"

	"fnc/internal/core/contract"
	"fnc/internal/shared/util/api"

	"github.com/danielgtaylor/huma/v2"
)

type AuthController struct {
	service AuthService
}

func (controller *AuthController) Login(c context.Context, req *contract.Request[LoginParams]) (*contract.Response[contract.ResponseSuccess[*AuthResponse]], error) {
	res, err := controller.service.Login(&req.Body)
	if err != nil {
		return nil, huma.Error401Unauthorized(err.Error())
	}

	return api.SendSuccess("Login successfully", res), nil
}

func RegisterRoute(app huma.API) {
	tags := []string{"Authentication"}
	c := new(AuthController)
	r := huma.NewGroup(app, "/auth")

	huma.Register(r, huma.Operation{
		Method:  http.MethodPost,
		Path:    "/login",
		Summary: "Login",
		Tags:    tags,
	}, c.Login)
}
