package models

import (
	"time"

	"github.com/shopspring/decimal"
)

type Account struct {
	ID        int             `json:"id,omitempty"`
	UserId    int             `json:"userId,omitempty"`
	User      *User           `json:"user,omitempty" gorm:"foreignKey:UserId;references:ID"`
	OwnedBy   int             `json:"ownedBy,omitempty"`
	Owner     *User           `json:"owner,omitempty" gorm:"foreignKey:OwnedBy;references:ID"`
	Ballance  decimal.Decimal `json:"ballance"`
	Priority  int             `json:"priority"`
	BankId    int             `json:"bankId,omitempty"`
	Bank      *Bank           `json:"bank,omitempty" gorm:"foreignKey:BankId;references:ID"`
	UnitId    int             `json:"unitId,omitempty"`
	Unit      *Unit           `json:"unit,omitempty" gorm:"foreignKey:UnitId;references:ID"`
	CreatedAt time.Time       `json:"createdAt"`
	UpdatedAt time.Time       `json:"updatedAt"`
}

type UpdateAccount struct {
	Ballance *decimal.Decimal
	Priority *int
}

func (ua UpdateAccount) ParseForUpdate() map[string]any {
	r := make(map[string]any)

	if ua.Ballance != nil {
		r["ballance"] = *ua.Ballance
	}

	if ua.Priority != nil {
		r["priority"] = *ua.Priority
	}

	return r
}
