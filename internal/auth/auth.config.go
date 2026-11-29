package auth

import (
	"os"
)

type AuthConfigs struct {
	JwtSecret string
}

func GetAuthConfigs() AuthConfigs {
	cnf := AuthConfigs{JwtSecret: "123456"}

	if jwtSecret := os.Getenv("JWT_SECRET"); jwtSecret != "" {
		cnf.JwtSecret = jwtSecret
	}

	return cnf
}
