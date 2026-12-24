package payment

import (
	"cmp"
	"context"
	"slices"
	"time"

	"gorm.io/gorm"

	"a.com/test/internal/database"
	"a.com/test/internal/httpx/dto/dtotype"
	errorx "a.com/test/internal/httpx/errors"
	"a.com/test/internal/models"
	"a.com/test/internal/payment/paymenttype"
)

const defaultPaidAt = "2020-01-01 00:00:00"

func (module *Module) GetPaymentCategoriesService() map[string]paymenttype.PaymentCategory {
	return module.GetPaymentCategoryOptionsLogic()
}

func (module *Module) GetAllPaymentsService(
	ctx context.Context,
	dto GetAllPaymentsDto,
	user models.User,
) (database.Paginated[models.Payment], *errorx.HandledError) {
	accountQuery := models.AccountRepository.Query(nil).Where("user_id = ?", user.ID)

	if dto.BankId != nil {
		accountQuery = accountQuery.Where("bank_id = ?", *dto.BankId)
	}

	if dto.UnitId != nil {
		accountQuery = accountQuery.Where("unit_id = ?", *dto.UnitId)
	}

	if dto.OwnedBy != nil {
		accountQuery = accountQuery.Where("owned_by = ?", *dto.OwnedBy)
	}

	accounts, accountErr := models.AccountRepository.FindAll(ctx, accountQuery)
	if accountErr != nil {
		return database.Paginated[models.Payment]{}, errorx.DatabaseError(accountErr)
	}

	accountIds := make([]int, 0, len(accounts))
	for _, account := range accounts {
		accountIds = append(accountIds, account.ID)
	}

	paymentQuery := models.PaymentRepository.Query(nil).Where("payments.account_id IN ?", accountIds)

	if dto.Category != "" {
		paymentQuery = paymentQuery.Where("payments.category = ?", dto.Category)
	}

	paymentQuery = paymentQuery.
		Joins(database.LeftJoin("Account"), nil).
		Joins(database.LeftJoin("Account.Bank"), nil).
		Joins(database.LeftJoin("Account.Unit"), nil).
		Order("payments.paid_at DESC")

	result, e := models.PaymentRepository.Paginate(ctx, paymentQuery, dto.Page, dto.Size)
	if e != nil {
		return database.Paginated[models.Payment]{}, errorx.DatabaseError(e)
	}

	return result, nil
}

func (module *Module) CreatePaymentService(
	ctx context.Context,
	dto CreatePaymentDto,
	user models.User,
) ([]models.Payment, *errorx.HandledError) {
	accountQuery := models.AccountRepository.Query(nil).
		Where("user_id = ?", user.ID).
		Where("bank_id = ?", *dto.BankId).
		Where("unit_id = ?", *dto.UnitId).
		Order("priority asc")

	accounts, accountErr := models.AccountRepository.FindAll(ctx, accountQuery)
	if accountErr != nil {
		return nil, errorx.DatabaseError(accountErr)
	}

	if len(accounts) == 0 {
		return nil, errorx.NotFoundError("no-accounts-found")
	}

	if dto.UncompletePaymentId != nil && *dto.UncompletePaymentId != 0 {
		uncompletePayment, uncompleteErr := models.UncompletePaymentRepository.FindOneById(
			ctx, *dto.UncompletePaymentId, nil,
		)
		if uncompleteErr != nil {
			return nil, errorx.DatabaseError(uncompleteErr)
		}

		if uncompletePayment.ID == 0 {
			return nil, errorx.NotFoundError("uncomplete-payment-not-found")
		}
	}

	targetUserId := cmp.Or(*dto.OwnerId, user.ID)

	hasTargetAccount := slices.ContainsFunc(accounts, func(account models.Account) bool {
		return account.OwnedBy == targetUserId
	})
	if !hasTargetAccount {
		return nil, errorx.NotFoundError("target-user-not-found")
	}

	sortedAccounts := module.SortAccountsLogic(accounts, targetUserId)
	selectedAccounts, remain := module.SelectAccountsForPaymentLogic(sortedAccounts, dto.Price.Decimal)

	if remain.IsPositive() {
		return nil, errorx.UnprocessableError("insufficient-balance")
	}

	paidAt, paidAtErr := time.ParseInLocation(
		dtotype.DateTimeLayout, cmp.Or(dto.PaidAt, defaultPaidAt), module.location,
	)
	if paidAtErr != nil {
		return nil, errorx.InternalError(paidAtErr)
	}

	payments := make([]models.Payment, 0, len(selectedAccounts))

	transactionErr := database.WithTransaction(ctx, func(tx *gorm.DB) error {
		for _, selected := range selectedAccounts {
			_, updateErr := models.AccountRepository.UpdateById(
				ctx,
				selected.ID,
				models.UpdateAccount{Ballance: &selected.Ballance},
				models.AccountRepository.Query(tx),
				false,
			)
			if updateErr != nil {
				return updateErr
			}
		}

		for _, selected := range selectedAccounts {
			payment, createErr := models.PaymentRepository.Create(ctx, models.Payment{
				AccountId:           selected.ID,
				Amount:              selected.Minus,
				Remain:              &selected.Ballance,
				Category:            dto.Category,
				Description:         dto.Description,
				IsFun:               *dto.IsFun,
				IsMaman:             *dto.IsMaman,
				PaidAt:              &paidAt,
				UncompletePaymentId: dto.UncompletePaymentId,
			}, tx)
			if createErr != nil {
				return createErr
			}

			if selected.OwnedBy != targetUserId {
				_, debtErr := models.AccountDebtRepository.Create(ctx, models.AccountDebt{
					Amount:     selected.Minus,
					PaymentId:  payment.ID,
					FromUserId: selected.OwnedBy,
					ToUserId:   targetUserId,
				}, tx)
				if debtErr != nil {
					return debtErr
				}
			}

			payments = append(payments, payment)
		}

		return nil
	})
	if transactionErr != nil {
		return nil, errorx.DatabaseError(transactionErr)
	}

	return payments, nil
}

func (module *Module) UpdatePaymentService(
	ctx context.Context,
	id int,
	dto UpdatePaymentDto,
	user models.User,
) (models.Payment, *errorx.HandledError) {
	payment, findErr := models.PaymentRepository.FindOne(
		ctx,
		models.PaymentRepository.Query(nil).
			Joins(database.InnerJoin("Account"), nil).
			Where("payments.id = ?", id).
			Where("Account.user_id = ?", user.ID),
	)
	if findErr != nil {
		return models.Payment{}, errorx.DatabaseError(findErr)
	}

	if payment.ID == 0 || payment.Account == nil {
		return models.Payment{}, errorx.NotFoundError("payment")
	}

	restored := module.RestoreBalanceLogic(payment.Account.Ballance, payment.Amount)

	if !module.HasSufficientBalanceLogic(restored, dto.Price.Decimal) {
		return models.Payment{}, errorx.UnprocessableError("insufficient-balance")
	}

	newBalance := module.DeductBalanceLogic(restored, dto.Price.Decimal)

	paidAt, paidAtErr := time.ParseInLocation(
		dtotype.DateTimeLayout, cmp.Or(dto.PaidAt, defaultPaidAt), module.location,
	)
	if paidAtErr != nil {
		return models.Payment{}, errorx.InternalError(paidAtErr)
	}

	transactionErr := database.WithTransaction(ctx, func(tx *gorm.DB) error {
		_, accountErr := models.AccountRepository.UpdateById(
			ctx,
			payment.AccountId,
			models.UpdateAccount{Ballance: &newBalance},
			models.AccountRepository.Query(tx),
			false,
		)
		if accountErr != nil {
			return accountErr
		}

		debt, debtErr := models.AccountDebtRepository.FindOne(
			ctx,
			models.AccountDebtRepository.Query(tx).Where("payment_id = ?", id),
		)
		if debtErr != nil {
			return debtErr
		}

		if debt.ID != 0 {
			_, debtUpdateErr := models.AccountDebtRepository.UpdateById(
				ctx,
				debt.ID,
				models.UpdateAccountDebt{Amount: &dto.Price.Decimal},
				models.AccountDebtRepository.Query(tx),
				false,
			)
			if debtUpdateErr != nil {
				return debtUpdateErr
			}
		}

		_, paymentErr := models.PaymentRepository.UpdateById(
			ctx,
			id,
			models.UpdatePayment{
				Amount:      &dto.Price.Decimal,
				Remain:      &newBalance,
				Category:    &dto.Category,
				Description: dto.Description,
				IsFun:       dto.IsFun,
				IsMaman:     dto.IsMaman,
				PaidAt:      &paidAt,
			},
			models.PaymentRepository.Query(tx),
			false,
		)

		return paymentErr
	})
	if transactionErr != nil {
		return models.Payment{}, errorx.DatabaseError(transactionErr)
	}

	updated, updatedErr := models.PaymentRepository.FindOneById(ctx, id, nil)
	if updatedErr != nil {
		return models.Payment{}, errorx.DatabaseError(updatedErr)
	}

	if updated.ID == 0 {
		return models.Payment{}, errorx.NotFoundError("PaymentModel")
	}

	return updated, nil
}

func (module *Module) DeletePaymentService(
	ctx context.Context,
	id int,
	user models.User,
) (int, *errorx.HandledError) {
	deleted := 0
	found := true

	transactionErr := database.WithTransaction(ctx, func(tx *gorm.DB) error {
		payment, findErr := models.PaymentRepository.FindOne(
			ctx,
			models.PaymentRepository.Query(tx).
				Joins(database.InnerJoin("Account"), nil).
				Where("payments.id = ?", id).
				Where("Account.user_id = ?", user.ID),
		)
		if findErr != nil {
			return findErr
		}

		if payment.ID == 0 || payment.Account == nil {
			found = false

			return nil
		}

		restored := module.RestoreBalanceLogic(payment.Account.Ballance, payment.Amount)

		_, accountErr := models.AccountRepository.UpdateById(
			ctx,
			payment.AccountId,
			models.UpdateAccount{Ballance: &restored},
			models.AccountRepository.Query(tx),
			false,
		)
		if accountErr != nil {
			return accountErr
		}

		_, debtErr := models.AccountDebtRepository.Delete(
			ctx,
			models.AccountDebtRepository.Query(tx).Where("payment_id = ?", id),
		)
		if debtErr != nil {
			return debtErr
		}

		count, deleteErr := models.PaymentRepository.Delete(
			ctx,
			models.PaymentRepository.Query(tx).Where("id = ?", id),
		)
		deleted = count

		return deleteErr
	})
	if transactionErr != nil {
		return 0, errorx.DatabaseError(transactionErr)
	}

	if !found {
		return 0, errorx.NotFoundError("payment")
	}

	return deleted, nil
}
