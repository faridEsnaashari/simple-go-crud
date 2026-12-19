package auth

import (
	"net/http"

	dtox "a.com/test/internal/httpx/dto"
	errorx "a.com/test/internal/httpx/errors"
	"a.com/test/internal/models"
)

func (module *Module) SigninHandler(req *http.Request, _ models.User) (SigninResponseDto, *errorx.HandledError) {
	var dto SigninDto

	data, err := dtox.ValidateDto(req.Body, dto, dtox.BodyParser)
	if err != nil {
		return SigninResponseDto{}, err
	}

	token, signinErr := module.SigninService(req.Context(), data)
	if signinErr != nil {
		return SigninResponseDto{}, signinErr
	}

	return SigninResponseDto{Token: token}, nil
}
