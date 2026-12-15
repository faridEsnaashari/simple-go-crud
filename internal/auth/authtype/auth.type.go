package authtype

import "github.com/golang-jwt/jwt/v5"

type UserPayload struct {
	jwt.RegisteredClaims
	ID   int
	Name string
}
