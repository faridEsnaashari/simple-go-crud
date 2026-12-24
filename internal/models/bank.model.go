package models

import (
	"time"
)

type Bank struct {
	ID        int       `json:"id,omitempty"`
	UserId    *int      `json:"userId,omitempty"`
	User      *User     `json:"user,omitempty" gorm:"foreignKey:UserId;references:ID"`
	Name      string    `json:"name,omitempty"`
	Symbol    string    `json:"symbol,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type UpdateBank struct{}

func (ul UpdateBank) ParseForUpdate() map[string]any {
	r := make(map[string]any)

	return r
}
