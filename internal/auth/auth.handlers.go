package auth

import (
	"net/http"

	dtox "a.com/test/internal/httpx/dto"
	errorx "a.com/test/internal/httpx/errors"
	"a.com/test/internal/models"
)

func (module *Module) SinginHandler(req *http.Request, user models.User) (SigninResponseDto, errorx.HandledError) {
	var dto SigninDto

	data, err, serverErr := dtox.ValidateDto(req.Body, dto, dtox.BodyParser)
	if serverErr != nil {
		return SigninResponseDto{}, errorx.InternalError(serverErr)
	}

	if err != nil {
		return SigninResponseDto{}, errorx.ValidationError(err)
	}

	return module.SigninService(req.Context(), data)
}
