package auth

import "github.com/golang-jwt/jwt/v5"

func GenerateToken(key []byte, payloads jwt.MapClaims, opts ...jwt.TokenOption) (string, error) {
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, payloads, opts...)
	s, err := t.SignedString(key)

	return s, err
}
