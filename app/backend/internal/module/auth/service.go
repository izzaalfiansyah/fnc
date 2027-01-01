package auth

import (
	"context"
	"errors"
	"time"

	"fnc/internal/infra/db"
	"fnc/internal/shared/util/password"

	"github.com/golang-jwt/jwt/v5"
	"gorm.io/gorm"
)

type AuthService struct{}

func (service *AuthService) Login(params *LoginParams) (*AuthResponse, error) {
	ctx := context.Background()
	user, err := gorm.G[db.User](db.Client).Where("email = ?", params.Email).First(ctx)
	if err != nil {
		return nil, errors.New("Invalid credentials")
	}

	if !password.Verify(user.Password, params.Password) {
		return nil, errors.New("Invalid credentials")
	}

	now := time.Now()
	accessPayload := jwt.MapClaims{
		"sub": user.ID,
		"typ": "access",
		"iat": now.Unix(),
		"exp": now.Add(15 * time.Minute).Unix(),
	}

	accessToken, err := GenerateToken(AccessTokenKey, accessPayload)
	if err != nil {
		return nil, err
	}

	refreshPayload := jwt.MapClaims{
		"sub": user.ID,
		"typ": "refresh",
		"iat": now.Unix(),
		"exp": now.Add(24 * time.Hour * 7).Unix(),
	}

	refreshToken, err := GenerateToken(RefreshTokenKey, refreshPayload)
	if err != nil {
		return nil, err
	}

	return &AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}
