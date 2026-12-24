package account

import (
	"time"

	"a.com/test/internal/httpx/dto/dtotype"
)

type GetAllAccountsDto struct {
	Page    int  `query:"page" validate:"min=1"`
	Size    int  `query:"size" validate:"min=1"`
	OwnedBy *int `query:"ownedBy"`
	BankId  *int `query:"bankId"`
	UnitId  *int `query:"unitId"`
	UserId  *int `query:"userId"`
}

type GetAccountStatisticDto struct {
	UnitId *int `query:"unitId"`
}

type CreateAccountDto struct {
	OwnedBy  *int            `json:"ownedBy" validate:"required"`
	Ballance *dtotype.Amount `json:"ballance" validate:"required"`
	BankId   *int            `json:"bankId" validate:"required"`
	UnitId   *int            `json:"unitId" validate:"required"`
	Priority *int            `json:"priority" validate:"required"`
}

func (dto CreateAccountDto) EnumValidation() *dtotype.DtoValidationFailed {
	if dto.Ballance != nil && !dto.Ballance.IsSafe() {
		return &dtotype.DtoValidationFailed{Field: "ballance", Tag: dtotype.AmountPrecisionExceeded}
	}

	return nil
}

type AccountOwnerResponseDto struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type AccountBankResponseDto struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Symbol string `json:"symbol"`
}

type AccountUnitResponseDto struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Symbol string `json:"symbol"`
}

type AccountResponseDto struct {
	ID        int                      `json:"id"`
	UserId    int                      `json:"userId"`
	OwnedBy   int                      `json:"ownedBy"`
	Ballance  dtotype.Amount           `json:"ballance"`
	Priority  int                      `json:"priority"`
	BankId    int                      `json:"bankId"`
	UnitId    int                      `json:"unitId"`
	CreatedAt time.Time                `json:"createdAt"`
	UpdatedAt time.Time                `json:"updatedAt"`
	Owner     *AccountOwnerResponseDto `json:"owner"`
	Bank      *AccountBankResponseDto  `json:"bank"`
	Unit      *AccountUnitResponseDto  `json:"unit"`
}

type FindAllAccountsResponseDto = dtotype.PaginatedResponseDto[AccountResponseDto]

type CreateAccountResponseDto struct {
	ID        int            `json:"id"`
	OwnedBy   int            `json:"ownedBy"`
	Ballance  dtotype.Amount `json:"ballance"`
	BankId    int            `json:"bankId"`
	UnitId    int            `json:"unitId"`
	Priority  int            `json:"priority"`
	UserId    int            `json:"userId"`
	UpdatedAt time.Time      `json:"updatedAt"`
	CreatedAt time.Time      `json:"createdAt"`
}

type AccountStatisticResponseDto struct {
	UnitId       int                     `json:"unitId"`
	Unit         *AccountUnitResponseDto `json:"unit"`
	Total        dtotype.Amount          `json:"total"`
	AccountCount int                     `json:"accountCount"`
}

type AccountWeeklyStatisticResponseDto struct {
	UnitId        int            `json:"unitId"`
	WeeklyIncome  dtotype.Amount `json:"weeklyIncome"`
	WeeklyPayment dtotype.Amount `json:"weeklyPayment"`
}
