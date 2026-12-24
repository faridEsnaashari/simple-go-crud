package account

import (
	"slices"

	"github.com/shopspring/decimal"

	"a.com/test/internal/models"
)

type AccountStatisticItem struct {
	UnitId       int
	Unit         *models.Unit
	Total        decimal.Decimal
	AccountCount int
}

type AccountWeeklyStatisticItem struct {
	UnitId        int
	WeeklyIncome  decimal.Decimal
	WeeklyPayment decimal.Decimal
}

func (module *Module) GroupAccountsByUnitLogic(accounts []models.Account) []AccountStatisticItem {
	indexByUnitId := make(map[int]int)
	items := make([]AccountStatisticItem, 0)

	for _, account := range accounts {
		index, exists := indexByUnitId[account.UnitId]
		if !exists {
			index = len(items)
			indexByUnitId[account.UnitId] = index
			items = append(items, AccountStatisticItem{UnitId: account.UnitId, Unit: account.Unit})
		}

		items[index].Total = items[index].Total.Add(account.Ballance)
		items[index].AccountCount++
	}

	slices.SortStableFunc(items, func(a, b AccountStatisticItem) int {
		if byTotal := b.Total.Cmp(a.Total); byTotal != 0 {
			return byTotal
		}

		return a.UnitId - b.UnitId
	})

	return items
}

func (module *Module) SumWeeklyPaymentIncomeByUnitLogic(
	accounts []models.Account,
	payments []models.Payment,
	incomes []models.Income,
) []AccountWeeklyStatisticItem {
	unitIdByAccountId := make(map[int]int, len(accounts))
	indexByUnitId := make(map[int]int)
	items := make([]AccountWeeklyStatisticItem, 0)

	for _, account := range accounts {
		unitIdByAccountId[account.ID] = account.UnitId

		if _, exists := indexByUnitId[account.UnitId]; !exists {
			items = append(items, AccountWeeklyStatisticItem{UnitId: account.UnitId})
			indexByUnitId[account.UnitId] = len(items) - 1
		}
	}

	slices.SortFunc(items, func(a, b AccountWeeklyStatisticItem) int {
		return a.UnitId - b.UnitId
	})

	for index, item := range items {
		indexByUnitId[item.UnitId] = index
	}

	for _, payment := range payments {
		unitId, known := unitIdByAccountId[payment.AccountId]
		if !known {
			continue
		}

		index := indexByUnitId[unitId]
		items[index].WeeklyPayment = items[index].WeeklyPayment.Add(payment.Amount)
	}

	for _, income := range incomes {
		unitId, known := unitIdByAccountId[income.AccountId]
		if !known {
			continue
		}

		index := indexByUnitId[unitId]
		items[index].WeeklyIncome = items[index].WeeklyIncome.Add(income.Amount)
	}

	return items
}
