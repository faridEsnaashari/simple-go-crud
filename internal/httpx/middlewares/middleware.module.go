package middlewares

import "a.com/test/internal/auth/authtype"

type AuthInjects interface {
	GetBearerTokenLogic(authorization string) string
	VerifyUserTokenLogic(token string) (authtype.UserPayload, error)
}

type Module struct {
	authInjects AuthInjects
}

func NewModule(authInjects AuthInjects) *Module {
	return &Module{
		authInjects: authInjects,
	}
}
