package models

import (
	"time"

	"github.com/shopspring/decimal"
)

type AccountDebt struct {
	ID         int             `json:"id,omitempty"`
	PaymentId  int             `json:"paymentId,omitempty"`
	Payment    *Payment        `json:"payment,omitempty" gorm:"foreignKey:PaymentId;references:ID"`
	FromUserId int             `json:"fromUserId,omitempty"`
	FromUser   *User           `json:"fromUser,omitempty" gorm:"foreignKey:FromUserId;references:ID"`
	ToUserId   int             `json:"toUserId,omitempty"`
	ToUser     *User           `json:"toUser,omitempty" gorm:"foreignKey:ToUserId;references:ID"`
	Amount     decimal.Decimal `json:"amount"`
	CreatedAt  time.Time       `json:"createdAt"`
	UpdatedAt  time.Time       `json:"updatedAt"`
}

type UpdateAccountDebt struct {
	Amount *decimal.Decimal
}

func (uad UpdateAccountDebt) ParseForUpdate() map[string]any {
	r := make(map[string]any)

	if uad.Amount != nil {
		r["amount"] = *uad.Amount
	}

	return r
}
