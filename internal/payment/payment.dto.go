package payment

import (
	"time"

	"a.com/test/internal/database"
	dtox "a.com/test/internal/httpx/dto"
	"a.com/test/internal/httpx/dto/dtotype"
	"a.com/test/internal/models"
	"a.com/test/internal/payment/paymenttype"
)

type PaymentCategoriesResponseDto map[string]paymenttype.PaymentCategory

type GetAllPaymentsDto struct {
	Page     int                             `query:"page" validate:"min=1"`
	Size     int                             `query:"size" validate:"min=1"`
	BankId   *int                            `query:"bankId"`
	UnitId   *int                            `query:"unitId"`
	OwnedBy  *int                            `query:"ownedBy"`
	Category paymenttype.PaymentCategoryEnum `query:"category"`
}

func (gapd GetAllPaymentsDto) EnumValidation() *dtotype.DtoValidationFailed {
	if gapd.Category == "" {
		return nil
	}

	return dtox.ValidateEnum(paymenttype.PaymentCategories(), gapd.Category, "category")
}

type CreatePaymentDto struct {
	Price               *dtotype.Amount                 `json:"price" validate:"required,amount"`
	BankId              *int                            `json:"bankId" validate:"required"`
	Category            paymenttype.PaymentCategoryEnum `json:"category" validate:"required"`
	Description         *string                         `json:"description"`
	IsFun               *bool                           `json:"isFun" validate:"required"`
	IsMaman             *bool                           `json:"isMaman" validate:"required"`
	OwnerId             *int                            `json:"ownerId" validate:"required"`
	PaidAt              string                          `json:"paidAt" validate:"omitempty,datetimedto"`
	UncompletePaymentId *int                            `json:"uncompletePaymentId"`
	UnitId              *int                            `json:"unitId" validate:"required"`
}

func (cpd CreatePaymentDto) EnumValidation() *dtotype.DtoValidationFailed {
	return dtox.ValidateEnum(paymenttype.PaymentCategories(), cpd.Category, "category")
}

type UpdatePaymentDto struct {
	Price       *dtotype.Amount                 `json:"price" validate:"required,amount"`
	Category    paymenttype.PaymentCategoryEnum `json:"category" validate:"required"`
	Description *string                         `json:"description"`
	IsFun       *bool                           `json:"isFun" validate:"required"`
	IsMaman     *bool                           `json:"isMaman" validate:"required"`
	PaidAt      string                          `json:"paidAt" validate:"omitempty,datetimedto"`
}

func (upd UpdatePaymentDto) EnumValidation() *dtotype.DtoValidationFailed {
	return dtox.ValidateEnum(paymenttype.PaymentCategories(), upd.Category, "category")
}

type PaymentBankResponseDto struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Symbol string `json:"symbol"`
}

type PaymentUnitResponseDto struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Symbol string `json:"symbol"`
}

type PaymentAccountResponseDto struct {
	ID      int                     `json:"id"`
	OwnedBy int                     `json:"ownedBy"`
	BankId  int                     `json:"bankId"`
	UnitId  int                     `json:"unitId"`
	Bank    *PaymentBankResponseDto `json:"bank"`
	Unit    *PaymentUnitResponseDto `json:"unit"`
}

type PaymentResponseDto struct {
	ID                  int                             `json:"id"`
	AccountId           int                             `json:"accountId"`
	Remain              *dtotype.Amount                 `json:"remain"`
	UncompletePaymentId *int                            `json:"uncompletePaymentId"`
	Amount              dtotype.Amount                  `json:"amount"`
	Category            paymenttype.PaymentCategoryEnum `json:"category"`
	Description         *string                         `json:"description"`
	IsMaman             bool                            `json:"isMaman"`
	IsFun               bool                            `json:"isFun"`
	PaidAt              *string                         `json:"paidAt"`
	CreatedAt           string                          `json:"createdAt"`
	UpdatedAt           string                          `json:"updatedAt"`
	Account             *PaymentAccountResponseDto      `json:"account,omitempty"`
}

type GetAllPaymentsResponseDto = dtotype.PaginatedResponseDto[PaymentResponseDto]

func ToPaymentResponseDto(payment models.Payment, location *time.Location) PaymentResponseDto {
	return PaymentResponseDto{
		ID:                  payment.ID,
		AccountId:           payment.AccountId,
		Remain:              dtotype.NewOptionalAmount(payment.Remain),
		UncompletePaymentId: payment.UncompletePaymentId,
		Amount:              dtotype.NewAmount(payment.Amount),
		Category:            payment.Category,
		Description:         payment.Description,
		IsMaman:             payment.IsMaman,
		IsFun:               payment.IsFun,
		PaidAt:              dtotype.FormatOptionalDateTime(payment.PaidAt, location),
		CreatedAt:           dtotype.FormatDateTime(payment.CreatedAt, location),
		UpdatedAt:           dtotype.FormatDateTime(payment.UpdatedAt, location),
		Account:             ToPaymentAccountResponseDto(payment.Account),
	}
}

func ToPaymentsResponseDto(payments []models.Payment, location *time.Location) []PaymentResponseDto {
	response := make([]PaymentResponseDto, 0, len(payments))
	for _, payment := range payments {
		response = append(response, ToPaymentResponseDto(payment, location))
	}

	return response
}

func ToGetAllPaymentsResponseDto(
	result database.Paginated[models.Payment],
	location *time.Location,
) GetAllPaymentsResponseDto {
	return GetAllPaymentsResponseDto{
		Rows:           ToPaymentsResponseDto(result.Rows, location),
		PaginationData: dtotype.PaginationDataResponseDto{Total: result.Count},
	}
}

func ToPaymentAccountResponseDto(account *models.Account) *PaymentAccountResponseDto {
	if account == nil {
		return nil
	}

	response := PaymentAccountResponseDto{
		ID:      account.ID,
		OwnedBy: account.OwnedBy,
		BankId:  account.BankId,
		UnitId:  account.UnitId,
	}

	if account.Bank != nil {
		response.Bank = &PaymentBankResponseDto{
			ID:     account.Bank.ID,
			Name:   account.Bank.Name,
			Symbol: account.Bank.Symbol,
		}
	}

	if account.Unit != nil {
		response.Unit = &PaymentUnitResponseDto{
			ID:     account.Unit.ID,
			Name:   account.Unit.Name,
			Symbol: account.Unit.Symbol,
		}
	}

	return &response
}

func ToDeletePaymentResponseDto(deleted int) any {
	if deleted == 0 {
		return struct{}{}
	}

	return deleted
}
