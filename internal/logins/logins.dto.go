package logins

type SigninDto struct {
	Username string `json:"username" validate:"required,min=3"`
	Password string `json:"password" validate:"required,min=3"`
}

type SigninResponseDto struct {
	Token string `json:"token"`
}
