package payment

import (
	"net/http"

	dtox "a.com/test/internal/httpx/dto"
	errorx "a.com/test/internal/httpx/errors"
	"a.com/test/internal/models"
)

func (module *Module) GetPaymentCategoriesHandler(
	_ *http.Request,
	_ models.User,
) (PaymentCategoriesResponseDto, *errorx.HandledError) {
	categories := module.GetPaymentCategoriesService()

	return PaymentCategoriesResponseDto(categories), nil
}

func (module *Module) GetAllPaymentsHandler(
	req *http.Request,
	user models.User,
) (GetAllPaymentsResponseDto, *errorx.HandledError) {
	dto, err := dtox.ValidateQuery(req.URL.Query(), GetAllPaymentsDto{Page: 1, Size: 20})
	if err != nil {
		return GetAllPaymentsResponseDto{}, err
	}

	result, e := module.GetAllPaymentsService(req.Context(), dto, user)
	if e != nil {
		return GetAllPaymentsResponseDto{}, e
	}

	return ToGetAllPaymentsResponseDto(result, module.location), nil
}

func (module *Module) CreatePaymentHandler(
	req *http.Request,
	user models.User,
) ([]PaymentResponseDto, *errorx.HandledError) {
	dto, err := dtox.ValidateDto(req.Body, CreatePaymentDto{}, dtox.BodyParser)
	if err != nil {
		return nil, err
	}

	payments, e := module.CreatePaymentService(req.Context(), dto, user)
	if e != nil {
		return nil, e
	}

	return ToPaymentsResponseDto(payments, module.location), nil
}

func (module *Module) UpdatePaymentHandler(
	req *http.Request,
	user models.User,
) (PaymentResponseDto, *errorx.HandledError) {
	id, pathErr := dtox.PathParser(req.PathValue("id"))
	if pathErr != nil {
		return PaymentResponseDto{}, pathErr
	}

	dto, err := dtox.ValidateDto(req.Body, UpdatePaymentDto{}, dtox.BodyParser)
	if err != nil {
		return PaymentResponseDto{}, err
	}

	payment, e := module.UpdatePaymentService(req.Context(), id, dto, user)
	if e != nil {
		return PaymentResponseDto{}, e
	}

	return ToPaymentResponseDto(payment, module.location), nil
}

func (module *Module) DeletePaymentHandler(
	req *http.Request,
	user models.User,
) (any, *errorx.HandledError) {
	id, err := dtox.PathParser(req.PathValue("id"))
	if err != nil {
		return nil, err
	}

	deleted, e := module.DeletePaymentService(req.Context(), id, user)
	if e != nil {
		return nil, e
	}

	return ToDeletePaymentResponseDto(deleted), nil
}
