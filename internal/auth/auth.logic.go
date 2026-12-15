package auth

import (
	"fmt"
	"strings"

	"github.com/golang-jwt/jwt/v5"

	"a.com/test/internal/auth/authtype"
)

func (module *Module) CreateUserTokenLogic(name string, id int) (string, error) {
	claims := authtype.UserPayload{
		ID:   id,
		Name: name,
	}

	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	token, err := t.SignedString([]byte(module.commonInjects.GetAuthConfigs().JwtSecret))

	return token, err
}

func (module *Module) VerifyUserTokenLogic(token string) (authtype.UserPayload, error) {
	secret := []byte(module.commonInjects.GetAuthConfigs().JwtSecret)

	var userPayload authtype.UserPayload

	r, err := jwt.ParseWithClaims(
		token,
		&userPayload,
		func(*jwt.Token) (any, error) { return secret, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
	)
	if err != nil {
		return authtype.UserPayload{}, err
	}

	if !r.Valid || userPayload.Name == "" || userPayload.ID == 0 {
		return authtype.UserPayload{}, fmt.Errorf("invalid token")
	}

	return userPayload, nil
}

func (module *Module) GetBearerTokenLogic(authorization string) string {
	bearer, token, f := strings.Cut(authorization, " ")

	if !f || bearer != "Bearer" || len(token) < 1 {
		return ""
	}

	return token
}
