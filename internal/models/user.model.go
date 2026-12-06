package models

import (
	"time"
)

type User struct {
	ID          int       `json:"id,omitempty"`
	Name        string    `json:"name,omitempty"`
	RelatedCode int       `json:"relatedCode,omitempty"`
	Password    string    `json:"password,omitempty"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type UpdateUser struct{}

func (ul UpdateUser) ParseForUpdate() map[string]any {
	r := make(map[string]any)

	return r
}
