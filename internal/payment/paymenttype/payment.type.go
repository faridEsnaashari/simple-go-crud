package paymenttype

import "github.com/shopspring/decimal"

type PaymentCategoryEnum string

const (
	PaymentCategoryFood          PaymentCategoryEnum = "FOOD"
	PaymentCategoryHalehoole     PaymentCategoryEnum = "HALEHOOLE"
	PaymentCategoryGymFood       PaymentCategoryEnum = "GYM_FOOD"
	PaymentCategorySmoke         PaymentCategoryEnum = "SMOKE"
	PaymentCategoryHome          PaymentCategoryEnum = "HOME"
	PaymentCategoryCoffe         PaymentCategoryEnum = "COFFE"
	PaymentCategoryGym           PaymentCategoryEnum = "GYM"
	PaymentCategoryRent          PaymentCategoryEnum = "RENT"
	PaymentCategoryFruit         PaymentCategoryEnum = "FRUIT"
	PaymentCategoryLoan          PaymentCategoryEnum = "LOAN"
	PaymentCategoryInternet      PaymentCategoryEnum = "INTERNET"
	PaymentCategoryCosmetics     PaymentCategoryEnum = "COSMETICS"
	PaymentCategoryTransfer      PaymentCategoryEnum = "TRANSFER"
	PaymentCategoryClothes       PaymentCategoryEnum = "CLOTHES"
	PaymentCategoryMS            PaymentCategoryEnum = "MS"
	PaymentCategoryNemidoonam    PaymentCategoryEnum = "NEMIDOONAM"
	PaymentCategoryCowork        PaymentCategoryEnum = "COWORK"
	PaymentCategoryBedehi        PaymentCategoryEnum = "BEDEHI"
	PaymentCategoryExchange      PaymentCategoryEnum = "EXCHANGE"
	PaymentCategoryBank          PaymentCategoryEnum = "BANK"
	PaymentCategoryDate          PaymentCategoryEnum = "DATE"
	PaymentCategoryGift          PaymentCategoryEnum = "GIFT"
	PaymentCategoryHealth        PaymentCategoryEnum = "HEALTH"
	PaymentCategoryEntertainment PaymentCategoryEnum = "ENTERTAINMENT"
)

type PaymentCategory struct {
	Key   PaymentCategoryEnum `json:"key,omitempty"`
	Value string              `json:"value,omitempty"`
}

type SelectedAccount struct {
	ID       int
	OwnedBy  int
	Ballance decimal.Decimal
	Minus    decimal.Decimal
}

func PaymentCategories() []PaymentCategoryEnum {
	return []PaymentCategoryEnum{
		PaymentCategoryFood,
		PaymentCategoryHalehoole,
		PaymentCategoryGymFood,
		PaymentCategorySmoke,
		PaymentCategoryHome,
		PaymentCategoryCoffe,
		PaymentCategoryGym,
		PaymentCategoryRent,
		PaymentCategoryFruit,
		PaymentCategoryLoan,
		PaymentCategoryInternet,
		PaymentCategoryCosmetics,
		PaymentCategoryTransfer,
		PaymentCategoryClothes,
		PaymentCategoryMS,
		PaymentCategoryNemidoonam,
		PaymentCategoryCowork,
		PaymentCategoryBedehi,
		PaymentCategoryExchange,
		PaymentCategoryBank,
		PaymentCategoryDate,
		PaymentCategoryGift,
		PaymentCategoryHealth,
		PaymentCategoryEntertainment,
	}
}
