package payment

import (
	"github.com/shopspring/decimal"

	"a.com/test/internal/models"
	"a.com/test/internal/payment/paymenttype"
)

func (module *Module) GetPaymentCategoryOptionsLogic() map[string]paymenttype.PaymentCategory {
	return map[string]paymenttype.PaymentCategory{
		"food":          {Key: paymenttype.PaymentCategoryFood, Value: "food"},
		"halehoole":     {Key: paymenttype.PaymentCategoryHalehoole, Value: "halehoole"},
		"gymFood":       {Key: paymenttype.PaymentCategoryGymFood, Value: "gym food"},
		"smoke":         {Key: paymenttype.PaymentCategorySmoke, Value: "smoke"},
		"home":          {Key: paymenttype.PaymentCategoryHome, Value: "home"},
		"coffe":         {Key: paymenttype.PaymentCategoryCoffe, Value: "coffe"},
		"gym":           {Key: paymenttype.PaymentCategoryGym, Value: "gym"},
		"rent":          {Key: paymenttype.PaymentCategoryRent, Value: "rent"},
		"fruit":         {Key: paymenttype.PaymentCategoryFruit, Value: "fruit"},
		"loan":          {Key: paymenttype.PaymentCategoryLoan, Value: "loan"},
		"internet":      {Key: paymenttype.PaymentCategoryInternet, Value: "internet"},
		"cosmetics":     {Key: paymenttype.PaymentCategoryCosmetics, Value: "cosmetics"},
		"transfer":      {Key: paymenttype.PaymentCategoryTransfer, Value: "transfer"},
		"clothes":       {Key: paymenttype.PaymentCategoryClothes, Value: "clothes"},
		"ms":            {Key: paymenttype.PaymentCategoryMS, Value: "ms"},
		"nemidoonam":    {Key: paymenttype.PaymentCategoryNemidoonam, Value: "nemidoonam"},
		"cowork":        {Key: paymenttype.PaymentCategoryCowork, Value: "cowork"},
		"bedehi":        {Key: paymenttype.PaymentCategoryBedehi, Value: "bedehi"},
		"exchange":      {Key: paymenttype.PaymentCategoryExchange, Value: "exchange"},
		"bank":          {Key: paymenttype.PaymentCategoryBank, Value: "bank"},
		"date":          {Key: paymenttype.PaymentCategoryDate, Value: "date"},
		"gift":          {Key: paymenttype.PaymentCategoryGift, Value: "gift"},
		"health":        {Key: paymenttype.PaymentCategoryHealth, Value: "health"},
		"entertainment": {Key: paymenttype.PaymentCategoryEntertainment, Value: "entertainment"},
	}
}

func (module *Module) SortAccountsLogic(accounts []models.Account, targetUserId int) []models.Account {
	sorted := make([]models.Account, 0, len(accounts))
	others := make([]models.Account, 0, len(accounts))

	for _, account := range accounts {
		if account.OwnedBy == targetUserId && len(sorted) == 0 {
			sorted = append(sorted, account)
			continue
		}

		if account.OwnedBy != targetUserId {
			others = append(others, account)
		}
	}

	return append(sorted, others...)
}

func (module *Module) SelectAccountsForPaymentLogic(
	accounts []models.Account,
	price decimal.Decimal,
) ([]paymenttype.SelectedAccount, decimal.Decimal) {
	remain := price
	selected := make([]paymenttype.SelectedAccount, 0, len(accounts))

	for _, account := range accounts {
		if !remain.IsPositive() {
			break
		}

		item := paymenttype.SelectedAccount{
			ID:       account.ID,
			OwnedBy:  account.OwnedBy,
			Ballance: account.Ballance,
			Minus:    decimal.Zero,
		}

		switch {
		case !account.Ballance.IsPositive():
		case remain.LessThanOrEqual(account.Ballance):
			item.Ballance = account.Ballance.Sub(remain)
			item.Minus = remain
			remain = decimal.Zero
		default:
			item.Ballance = decimal.Zero
			item.Minus = account.Ballance
			remain = remain.Sub(account.Ballance)
		}

		selected = append(selected, item)
	}

	return selected, remain
}

func (module *Module) GetPriceLogic(price decimal.Decimal) decimal.Decimal {
	return price.Floor()
}

func (module *Module) RestoreBalanceLogic(currentBalance, paidAmount decimal.Decimal) decimal.Decimal {
	return currentBalance.Add(paidAmount)
}

func (module *Module) DeductBalanceLogic(restoredBalance, newAmount decimal.Decimal) decimal.Decimal {
	return restoredBalance.Sub(newAmount)
}

func (module *Module) HasSufficientBalanceLogic(balance, amount decimal.Decimal) bool {
	return balance.GreaterThanOrEqual(amount)
}
