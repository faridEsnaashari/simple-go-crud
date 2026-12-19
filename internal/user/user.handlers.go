package user

import (
	"net/http"

	errorx "a.com/test/internal/httpx/errors"
	"a.com/test/internal/models"
)

func (module *Module) FindRelatedUsersHandler(
	req *http.Request,
	user models.User,
) (RelatedUserResponseDto, *errorx.HandledError) {
	users, e := module.FindRelatedUsersService(req.Context(), user)

	if e != nil {
		return nil, e
	}

	response := make(RelatedUserResponseDto, 0, len(users))
	for _, u := range users {
		response = append(response, RelatedUserUserResponseDto{
			ID:   u.ID,
			Name: u.Name,
		})
	}

	return response, nil
}
