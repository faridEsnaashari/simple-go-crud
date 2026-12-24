package models

import (
	"time"

	"github.com/shopspring/decimal"

	"a.com/test/internal/payment/paymenttype"
)

type Payment struct {
	ID                  int                             `json:"id,omitempty"`
	AccountId           int                             `json:"accountId,omitempty"`
	Account             *Account                        `json:"account,omitempty" gorm:"foreignKey:AccountId"`
	Amount              decimal.Decimal                 `json:"amount"`
	Category            paymenttype.PaymentCategoryEnum `json:"category,omitempty"`
	Description         *string                         `json:"description,omitempty"`
	UncompletePaymentId *int                            `json:"uncompletePaymentId,omitempty"`
	IsMaman             bool                            `json:"isMaman"`
	IsFun               bool                            `json:"isFun"`
	Remain              *decimal.Decimal                `json:"remain,omitempty"`
	PaidAt              *time.Time                      `json:"paidAt,omitempty"`
	CreatedAt           time.Time                       `json:"createdAt"`
	UpdatedAt           time.Time                       `json:"updatedAt"`
}

type UpdatePayment struct {
	Amount      *decimal.Decimal
	Remain      *decimal.Decimal
	Category    *paymenttype.PaymentCategoryEnum
	Description *string
	IsMaman     *bool
	IsFun       *bool
	PaidAt      *time.Time
}

func (up UpdatePayment) ParseForUpdate() map[string]any {
	r := make(map[string]any)

	if up.Amount != nil {
		r["amount"] = *up.Amount
	}

	if up.Remain != nil {
		r["remain"] = *up.Remain
	}

	if up.Category != nil {
		r["category"] = *up.Category
	}

	if up.Description != nil {
		r["description"] = *up.Description
	}

	if up.IsMaman != nil {
		r["is_maman"] = *up.IsMaman
	}

	if up.IsFun != nil {
		r["is_fun"] = *up.IsFun
	}

	if up.PaidAt != nil {
		r["paid_at"] = *up.PaidAt
	}

	return r
}
