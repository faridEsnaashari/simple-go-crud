package auth

import (
	"errors"
	"os"
)

type Configs struct {
	JwtSecret string
}

func GetConfigs() (Configs, error) {
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		return Configs{}, errors.New("wrong auth config: JWT_SECRET is required")
	}

	return Configs{JwtSecret: jwtSecret}, nil
}
