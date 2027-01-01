package auth

type AuthResponse struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
}

type LoginParams struct {
	Email    string `json:"email" format:"email"`
	Password string `json:"password"`
}
