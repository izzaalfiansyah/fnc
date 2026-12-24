package auth

import (
	"context"
	"net/http"

	"lentera/util/api"

	"github.com/danielgtaylor/huma/v2"
)

type AuthController struct {
	service AuthService
}

func (controller *AuthController) Login(c context.Context, req *api.Request[LoginParams]) (*api.Response[api.ResponseSuccess[*AuthResponse]], error) {
	res, err := controller.service.Login(&req.Body)
	if err != nil {
		return nil, huma.Error401Unauthorized(err.Error())
	}

	return api.SendSucess("Login successfully", res), nil
}

func RegisterRoute(app huma.API, email string, password string) {
	tags := []string{"Authentication"}
	c := new(AuthController)
	c.service.Email = email
	c.service.Password = password
	r := huma.NewGroup(app, "/auth")

	huma.Register(r, huma.Operation{
		Method:  http.MethodPost,
		Path:    "/login",
		Summary: "Login",
		Tags:    tags,
	}, c.Login)
}
