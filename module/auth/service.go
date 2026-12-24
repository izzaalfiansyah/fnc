package auth

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type AuthService struct {
	Email    string
	Password string
}

func (service *AuthService) Login(params *LoginParams) (*AuthResponse, error) {
	if params.Email != service.Email || params.Password != service.Password {
		return nil, errors.New("Invalid credentials")
	}

	userID := 1

	now := time.Now()
	accessPayload := jwt.MapClaims{
		"sub":   userID,
		"email": service.Email,
		"typ":   "access",
		"iat":   now.Unix(),
		"exp":   now.Add(15 * time.Minute).Unix(),
	}

	accessToken, err := GenerateToken(AccessTokenKey, accessPayload)
	if err != nil {
		return nil, err
	}

	refreshPayload := jwt.MapClaims{
		"sub":   userID,
		"email": service.Email,
		"typ":   "refresh",
		"iat":   now.Unix(),
		"exp":   now.Add(24 * time.Hour * 7).Unix(),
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
