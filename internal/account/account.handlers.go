package account

import (
	"net/http"

	dtox "a.com/test/internal/httpx/dto"
	"a.com/test/internal/httpx/dto/dtotype"
	errorx "a.com/test/internal/httpx/errors"
	"a.com/test/internal/models"
)

func (module *Module) FindAllAccountsHandler(
	req *http.Request,
	user models.User,
) (FindAllAccountsResponseDto, *errorx.HandledError) {
	dto, err := dtox.ValidateQuery(req.URL.Query(), GetAllAccountsDto{Page: 1, Size: 20})
	if err != nil {
		return FindAllAccountsResponseDto{}, err
	}

	result, e := module.FindAllAccountsService(req.Context(), dto, user)
	if e != nil {
		return FindAllAccountsResponseDto{}, e
	}

	rows := make([]AccountResponseDto, 0, len(result.Rows))
	for _, account := range result.Rows {
		rows = append(rows, toAccountResponseDto(account))
	}

	return FindAllAccountsResponseDto{
		Rows:           rows,
		PaginationData: dtotype.PaginationDataResponseDto{Total: result.Count},
	}, nil
}

func (module *Module) FindOneAccountHandler(
	req *http.Request,
	user models.User,
) (AccountResponseDto, *errorx.HandledError) {
	id, err := dtox.PathParser(req.PathValue("id"))
	if err != nil {
		return AccountResponseDto{}, err
	}

	account, e := module.FindOneAccountService(req.Context(), id, user)
	if e != nil {
		return AccountResponseDto{}, e
	}

	return toAccountResponseDto(account), nil
}

func (module *Module) GetGroupByUnitHandler(
	req *http.Request,
	user models.User,
) ([]AccountStatisticResponseDto, *errorx.HandledError) {
	dto, err := dtox.ValidateQuery(req.URL.Query(), GetAccountStatisticDto{})
	if err != nil {
		return nil, err
	}

	items, e := module.GetGroupByUnitService(req.Context(), dto, user)
	if e != nil {
		return nil, e
	}

	response := make([]AccountStatisticResponseDto, 0, len(items))
	for _, item := range items {
		response = append(response, AccountStatisticResponseDto{
			UnitId:       item.UnitId,
			Unit:         toAccountUnitResponseDto(item.Unit),
			Total:        dtotype.NewAmount(item.Total),
			AccountCount: item.AccountCount,
		})
	}

	return response, nil
}

func (module *Module) GetWeeklyPaymentIncomeHandler(
	req *http.Request,
	user models.User,
) ([]AccountWeeklyStatisticResponseDto, *errorx.HandledError) {
	dto, err := dtox.ValidateQuery(req.URL.Query(), GetAccountStatisticDto{})
	if err != nil {
		return nil, err
	}

	items, e := module.GetWeeklyPaymentIncomeService(req.Context(), dto, user)
	if e != nil {
		return nil, e
	}

	response := make([]AccountWeeklyStatisticResponseDto, 0, len(items))
	for _, item := range items {
		response = append(response, AccountWeeklyStatisticResponseDto{
			UnitId:        item.UnitId,
			WeeklyIncome:  dtotype.NewAmount(item.WeeklyIncome),
			WeeklyPayment: dtotype.NewAmount(item.WeeklyPayment),
		})
	}

	return response, nil
}

func (module *Module) CreateAccountHandler(
	req *http.Request,
	user models.User,
) (CreateAccountResponseDto, *errorx.HandledError) {
	dto, err := dtox.ValidateDto(req.Body, CreateAccountDto{}, dtox.BodyParser)
	if err != nil {
		return CreateAccountResponseDto{}, err
	}

	account, e := module.CreateAccountService(req.Context(), dto, user)
	if e != nil {
		return CreateAccountResponseDto{}, e
	}

	return CreateAccountResponseDto{
		ID:        account.ID,
		OwnedBy:   account.OwnedBy,
		Ballance:  dtotype.NewAmount(account.Ballance),
		BankId:    account.BankId,
		UnitId:    account.UnitId,
		Priority:  account.Priority,
		UserId:    account.UserId,
		UpdatedAt: account.UpdatedAt,
		CreatedAt: account.CreatedAt,
	}, nil
}

func (module *Module) DeleteAccountHandler(
	req *http.Request,
	user models.User,
) (any, *errorx.HandledError) {
	id, err := dtox.PathParser(req.PathValue("id"))
	if err != nil {
		return nil, err
	}

	deleted, e := module.DeleteAccountService(req.Context(), id, user)
	if e != nil {
		return nil, e
	}

	if deleted == 0 {
		return struct{}{}, nil
	}

	return deleted, nil
}

func toAccountResponseDto(account models.Account) AccountResponseDto {
	response := AccountResponseDto{
		ID:        account.ID,
		UserId:    account.UserId,
		OwnedBy:   account.OwnedBy,
		Ballance:  dtotype.NewAmount(account.Ballance),
		Priority:  account.Priority,
		BankId:    account.BankId,
		UnitId:    account.UnitId,
		CreatedAt: account.CreatedAt,
		UpdatedAt: account.UpdatedAt,
		Unit:      toAccountUnitResponseDto(account.Unit),
	}

	if account.Owner != nil {
		response.Owner = &AccountOwnerResponseDto{ID: account.Owner.ID, Name: account.Owner.Name}
	}

	if account.Bank != nil {
		response.Bank = &AccountBankResponseDto{
			ID:     account.Bank.ID,
			Name:   account.Bank.Name,
			Symbol: account.Bank.Symbol,
		}
	}

	return response
}

func toAccountUnitResponseDto(unit *models.Unit) *AccountUnitResponseDto {
	if unit == nil {
		return nil
	}

	return &AccountUnitResponseDto{ID: unit.ID, Name: unit.Name, Symbol: unit.Symbol}
}
