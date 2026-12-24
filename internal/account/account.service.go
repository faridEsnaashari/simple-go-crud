package account

import (
	"context"
	"time"

	"gorm.io/gorm"

	"a.com/test/internal/database"
	errorx "a.com/test/internal/httpx/errors"
	"a.com/test/internal/models"
)

func (module *Module) FindAllAccountsService(
	ctx context.Context,
	dto GetAllAccountsDto,
	user models.User,
) (database.Paginated[models.Account], *errorx.HandledError) {
	targetUserId, resolveErr := module.userInjects.ResolveTargetUserIdService(ctx, dto.UserId, user)
	if resolveErr != nil {
		return database.Paginated[models.Account]{}, resolveErr
	}

	query := models.AccountRepository.Query(nil).Where("accounts.user_id = ?", targetUserId)

	if dto.OwnedBy != nil {
		query = query.Where("accounts.owned_by = ?", *dto.OwnedBy)
	}

	if dto.BankId != nil {
		query = query.Where("accounts.bank_id = ?", *dto.BankId)
	}

	if dto.UnitId != nil {
		query = query.Where("accounts.unit_id = ?", *dto.UnitId)
	}

	query = query.
		Joins(database.InnerJoin("Owner"), nil).
		Joins(database.InnerJoin("Bank"), nil).
		Joins(database.InnerJoin("Unit"), nil)

	result, e := models.AccountRepository.Paginate(ctx, query, dto.Page, dto.Size)
	if e != nil {
		return database.Paginated[models.Account]{}, errorx.DatabaseError(e)
	}

	return result, nil
}

func (module *Module) FindOneAccountService(
	ctx context.Context,
	id int,
	user models.User,
) (models.Account, *errorx.HandledError) {
	query := models.AccountRepository.
		Query(nil).
		Where("accounts.id = ? AND accounts.user_id = ?", id, user.ID).
		Joins(database.InnerJoin("Owner"), nil).
		Joins(database.InnerJoin("Bank"), nil).
		Joins(database.InnerJoin("Unit"), nil)

	account, e := models.AccountRepository.FindOne(ctx, query)
	if e != nil {
		return models.Account{}, errorx.DatabaseError(e)
	}

	if account.ID == 0 {
		return models.Account{}, errorx.NotFoundMessageError("not found")
	}

	return account, nil
}

func (module *Module) GetGroupByUnitService(
	ctx context.Context,
	dto GetAccountStatisticDto,
	user models.User,
) ([]AccountStatisticItem, *errorx.HandledError) {
	query := module.statisticQuery(dto, user).Joins(database.InnerJoin("Unit"), nil)

	accounts, e := models.AccountRepository.FindAll(ctx, query)
	if e != nil {
		return nil, errorx.DatabaseError(e)
	}

	return module.GroupAccountsByUnitLogic(accounts), nil
}

func (module *Module) GetWeeklyPaymentIncomeService(
	ctx context.Context,
	dto GetAccountStatisticDto,
	user models.User,
) ([]AccountWeeklyStatisticItem, *errorx.HandledError) {
	accounts, e := models.AccountRepository.FindAll(ctx, module.statisticQuery(dto, user))
	if e != nil {
		return nil, errorx.DatabaseError(e)
	}

	if len(accounts) == 0 {
		return module.SumWeeklyPaymentIncomeByUnitLogic(accounts, nil, nil), nil
	}

	accountIds := make([]int, 0, len(accounts))
	for _, account := range accounts {
		accountIds = append(accountIds, account.ID)
	}

	weekAgo := time.Now().AddDate(0, 0, -7)

	payments, paymentErr := models.PaymentRepository.FindAll(
		ctx,
		models.PaymentRepository.Query(nil).Where("account_id IN ? AND paid_at >= ?", accountIds, weekAgo),
	)
	if paymentErr != nil {
		return nil, errorx.DatabaseError(paymentErr)
	}

	incomes, incomeErr := models.IncomeRepository.FindAll(
		ctx,
		models.IncomeRepository.Query(nil).Where("account_id IN ? AND paid_at >= ?", accountIds, weekAgo),
	)
	if incomeErr != nil {
		return nil, errorx.DatabaseError(incomeErr)
	}

	return module.SumWeeklyPaymentIncomeByUnitLogic(accounts, payments, incomes), nil
}

func (module *Module) CreateAccountService(
	ctx context.Context,
	dto CreateAccountDto,
	user models.User,
) (models.Account, *errorx.HandledError) {
	for _, userId := range []int{user.ID, *dto.OwnedBy} {
		found, e := models.UserRepository.FindOneById(ctx, userId, nil)
		if e != nil {
			return models.Account{}, errorx.DatabaseError(e)
		}

		if found.ID == 0 {
			return models.Account{}, errorx.NotFoundError("UserModel")
		}
	}

	unit, unitErr := models.UnitRepository.FindOne(
		ctx,
		models.UnitRepository.Query(nil).
			Where("id = ? AND (user_id IS NULL OR user_id = ?)", *dto.UnitId, user.ID),
	)
	if unitErr != nil {
		return models.Account{}, errorx.DatabaseError(unitErr)
	}

	if unit.ID == 0 {
		return models.Account{}, errorx.NotFoundMessageError("unit-not-found")
	}

	bank, bankErr := models.BankRepository.FindOne(
		ctx,
		models.BankRepository.Query(nil).
			Where("id = ? AND (user_id IS NULL OR user_id = ?)", *dto.BankId, user.ID),
	)
	if bankErr != nil {
		return models.Account{}, errorx.DatabaseError(bankErr)
	}

	if bank.ID == 0 {
		return models.Account{}, errorx.NotFoundMessageError("bank-not-found")
	}

	existing, existingErr := models.AccountRepository.FindOne(
		ctx,
		models.AccountRepository.Query(nil).Where(
			"user_id = ? AND owned_by = ? AND bank_id = ? AND unit_id = ?",
			user.ID, *dto.OwnedBy, *dto.BankId, *dto.UnitId,
		),
	)
	if existingErr != nil {
		return models.Account{}, errorx.DatabaseError(existingErr)
	}

	if existing.ID != 0 {
		return models.Account{}, errorx.ConflictError("account-exist")
	}

	created, createErr := models.AccountRepository.Create(ctx, models.Account{
		UserId:   user.ID,
		OwnedBy:  *dto.OwnedBy,
		Ballance: dto.Ballance.Decimal,
		BankId:   *dto.BankId,
		UnitId:   *dto.UnitId,
		Priority: *dto.Priority,
	}, nil)
	if createErr != nil {
		return models.Account{}, errorx.DatabaseError(createErr)
	}

	return created, nil
}

func (module *Module) DeleteAccountService(
	ctx context.Context,
	id int,
	user models.User,
) (int, *errorx.HandledError) {
	deleted, e := models.AccountRepository.Delete(
		ctx,
		models.AccountRepository.Query(nil).Where("id = ? AND user_id = ?", id, user.ID),
	)
	if e != nil {
		return 0, errorx.DatabaseError(e)
	}

	return deleted, nil
}

func (module *Module) statisticQuery(
	dto GetAccountStatisticDto,
	user models.User,
) gorm.ChainInterface[models.Account] {
	query := models.AccountRepository.Query(nil).Where("accounts.user_id = ?", user.ID)

	if dto.UnitId != nil {
		query = query.Where("accounts.unit_id = ?", *dto.UnitId)
	}

	return query
}
