package account

import (
	"context"

	errorx "a.com/test/internal/httpx/errors"
	"a.com/test/internal/models"
)

type UserInjects interface {
	ResolveTargetUserIdService(
		ctx context.Context,
		requestedUserId *int,
		user models.User,
	) (int, *errorx.HandledError)
}

type Module struct {
	userInjects UserInjects
}

func NewModule(userInjects UserInjects) *Module {
	return &Module{
		userInjects: userInjects,
	}
}
