package dtox

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"

	"github.com/go-playground/validator/v10"

	"a.com/test/internal/httpx/dto/dtotype"
	errorx "a.com/test/internal/httpx/errors"
)

var v = validator.New(validator.WithRequiredStructEnabled())

func PathParser(path string) (int, *errorx.HandledError) {
	data, parseError := strconv.Atoi(path)

	if parseError != nil {
		return 0, errorx.ValidationError([]dtotype.DtoValidationFailed{{
			Field: path,
			Tag:   "wrong path",
		}}, nil)
	}

	return data, nil
}

func BodyParser[D any](reqData io.Reader, data D) (D, dtotype.DtoValidationFailed) {
	parseError := json.NewDecoder(reqData).Decode(&data)

	var zero D

	if parseError != nil {
		return zero, dtotype.DtoValidationFailed{
			Field: parseError.Error(),
			Tag:   parseError.Error(),
		}
	}

	return data, dtotype.DtoValidationFailed{}
}

func ValidateDto[D any](
	reqData io.Reader, dto D, parser func(io.Reader, D) (D, dtotype.DtoValidationFailed),
) (D, *errorx.HandledError) {
	data, parseError := parser(reqData, dto)

	var zero D
	if parseError.Field != "" {
		return zero, errorx.ValidationError([]dtotype.DtoValidationFailed{parseError}, nil)
	}

	if err := v.Struct(data); err != nil {
		var validationErrors validator.ValidationErrors

		if !errors.As(err, &validationErrors) {
			return zero, errorx.ValidationError(nil, fmt.Errorf("validation server error: %w", err))
		}

		var failedValidations []dtotype.DtoValidationFailed

		for _, fe := range validationErrors {
			failedValidations = append(failedValidations, dtotype.DtoValidationFailed{
				Field: fe.Field(),
				Tag:   fe.Tag(),
			})
		}

		return zero, errorx.ValidationError(failedValidations, nil)
	}
	if val, ok := any(data).(WithEnumValidation); ok {
		if enumErr := val.EnumValidation(); enumErr != nil {
			return zero, errorx.ValidationError([]dtotype.DtoValidationFailed{*enumErr}, nil)
		}
	}

	return data, nil
}

type WithEnumValidation interface {
	EnumValidation() *dtotype.DtoValidationFailed
}
