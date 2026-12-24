package models

import (
	"time"

	"github.com/shopspring/decimal"
)

type UncompletePayment struct {
	ID          int             `json:"id,omitempty"`
	Amount      decimal.Decimal `json:"amount"`
	Description string          `json:"description"`
	PaidAt      *time.Time      `json:"paidAt,omitempty"`
	Source      string          `json:"source,omitempty"`
	Type        string          `json:"type,omitempty"`
	Remain      decimal.Decimal `json:"remain"`
	AccountId   int             `json:"accountId,omitempty"`
	Account     *Account        `json:"account,omitempty" gorm:"foreignKey:AccountId;references:ID"`
	CreatedAt   time.Time       `json:"createdAt"`
	UpdatedAt   time.Time       `json:"updatedAt"`
}

type UpdateUncompletePayment struct{}

func (uup UpdateUncompletePayment) ParseForUpdate() map[string]any {
	r := make(map[string]any)

	return r
}
