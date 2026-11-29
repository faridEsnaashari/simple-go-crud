package auth

import (
	"fmt"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

type UserPayload struct {
	jwt.RegisteredClaims
	ID   int
	Name string
}

func CreateUserToken(name string, id int) (string, error) {
	claims := UserPayload{
		ID:   id,
		Name: name,
	}

	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	token, err := t.SignedString([]byte(GetAuthConfigs().JwtSecret))

	return token, err
}

func VerifyUserToken(token string) (UserPayload, error) {
	secret := []byte(GetAuthConfigs().JwtSecret)

	var userPayload UserPayload

	r, err := jwt.ParseWithClaims(
		token,
		&userPayload,
		func(*jwt.Token) (any, error) { return secret, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
	)
	if err != nil {
		return UserPayload{}, err
	}

	if !r.Valid || userPayload.Name == "" || userPayload.ID == 0 {
		return UserPayload{}, fmt.Errorf("invalid token")
	}

	return userPayload, nil
}

func GetBearerToken(authorization string) string {
	bearer, token, f := strings.Cut(authorization, " ")

	if !f || bearer != "Bearer" || len(token) < 1 {
		return ""
	}

	return token
}
