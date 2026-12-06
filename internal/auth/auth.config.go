package auth

import (
	"os"
)

type Configs struct {
	JwtSecret string
}

func GetConfigs() Configs {
	cnf := Configs{JwtSecret: "123456"}

	if jwtSecret := os.Getenv("JWT_SECRET"); jwtSecret != "" {
		cnf.JwtSecret = jwtSecret
	}

	return cnf
}
