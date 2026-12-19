package models

import (
	"time"
)

type UserRelation struct {
	ID        int       `json:"id,omitempty"`
	UserId    *int      `json:"userId,omitempty"`
	User      *User     `json:"user,omitempty" gorm:"foreignKey:UserId;references:ID"`
	RelatedTo *int      `json:"relatedTo,omitempty"`
	Related   *User     `json:"related,omitempty" gorm:"foreignKey:RelatedTo;references:ID"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type UpdateUserRelation struct{}

func (ul UpdateUserRelation) ParseForUpdate() map[string]any {
	r := make(map[string]any)

	return r
}
