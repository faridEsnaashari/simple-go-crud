package models

import (
	"time"

	"github.com/shopspring/decimal"
)

type Income struct {
	ID                  int              `json:"id,omitempty"`
	AccountId           int              `json:"accountId,omitempty"`
	Amount              decimal.Decimal  `json:"amount"`
	Category            string           `json:"category,omitempty"`
	Description         *string          `json:"description,omitempty"`
	UncompletePaymentId *int             `json:"uncompletePaymentId,omitempty"`
	Remain              *decimal.Decimal `json:"remain,omitempty"`
	PaidAt              *time.Time       `json:"paidAt,omitempty"`
	CreatedAt           time.Time        `json:"createdAt"`
	UpdatedAt           time.Time        `json:"updatedAt"`
}

type UpdateIncome struct{}

func (ui UpdateIncome) ParseForUpdate() map[string]any {
	r := make(map[string]any)

	return r
}
