package dtox

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"reflect"
	"slices"
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/shopspring/decimal"

	"a.com/test/internal/httpx/dto/dtotype"
	errorx "a.com/test/internal/httpx/errors"
)

const (
	amountTag   = "amount"
	dateTimeTag = "datetimedto"
)

var v = newValidator()

func newValidator() *validator.Validate {
	instance := validator.New(validator.WithRequiredStructEnabled())

	instance.RegisterAlias(dateTimeTag, "datetime="+dtotype.DateTimeLayout)

	instance.RegisterCustomTypeFunc(func(field reflect.Value) any {
		if amount, ok := field.Interface().(dtotype.Amount); ok {
			return amount.String()
		}

		return nil
	}, dtotype.Amount{})

	if err := instance.RegisterValidation(amountTag, func(field validator.FieldLevel) bool {
		value, err := decimal.NewFromString(field.Field().String())

		return err == nil && dtotype.NewAmount(value).IsSafe()
	}); err != nil {
		panic(err)
	}

	return instance
}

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

	return validateStruct(data)
}

func QueryParser[D any](values url.Values, data D) (D, dtotype.DtoValidationFailed) {
	var zero D

	target := reflect.ValueOf(&data).Elem()
	if target.Kind() != reflect.Struct {
		return zero, dtotype.DtoValidationFailed{Field: "query", Tag: "struct"}
	}

	for i := range target.NumField() {
		name := target.Type().Field(i).Tag.Get("query")
		raw := values.Get(name)

		if name == "" || raw == "" {
			continue
		}

		field := target.Field(i)

		if field.Kind() == reflect.String {
			field.SetString(raw)
			continue
		}

		number, parseError := strconv.Atoi(raw)
		if parseError != nil {
			return zero, dtotype.DtoValidationFailed{Field: name, Tag: "number"}
		}

		switch {
		case field.Kind() == reflect.Int:
			field.SetInt(int64(number))
		case field.Kind() == reflect.Pointer && field.Type().Elem().Kind() == reflect.Int:
			field.Set(reflect.ValueOf(&number))
		default:
			return zero, dtotype.DtoValidationFailed{Field: name, Tag: "unsupported"}
		}
	}

	return data, dtotype.DtoValidationFailed{}
}

func ValidateQuery[D any](values url.Values, dto D) (D, *errorx.HandledError) {
	data, parseError := QueryParser(values, dto)

	var zero D
	if parseError.Field != "" {
		return zero, errorx.ValidationError([]dtotype.DtoValidationFailed{parseError}, nil)
	}

	return validateStruct(data)
}

func validateStruct[D any](data D) (D, *errorx.HandledError) {
	var zero D

	if err := v.Struct(data); err != nil {
		var validationErrors validator.ValidationErrors

		if !errors.As(err, &validationErrors) {
			return zero, errorx.ValidationError(nil, fmt.Errorf("validation server error: %w", err))
		}

		var failedValidations []dtotype.DtoValidationFailed

		for _, fe := range validationErrors {
			tag := fe.Tag()
			if tag == amountTag {
				tag = dtotype.AmountPrecisionExceeded
			}

			failedValidations = append(failedValidations, dtotype.DtoValidationFailed{
				Field: fe.Field(),
				Tag:   tag,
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

func ValidateEnum[T ~string](valids []T, value T, field string) *dtotype.DtoValidationFailed {
	if slices.Contains(valids, value) {
		return nil
	}

	err := errorx.EnumFailed(field, valids)

	return &err
}
