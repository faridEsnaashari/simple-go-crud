package item

import (
	"time"
)

type Item struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type UpdateItem struct {
	Title *string `json:"title"`
}

func (ul UpdateItem) ParseForUpdate() map[string]any {
	r := make(map[string]any)

	if ul.Title != nil {
		r["title"] = *ul.Title
	}

	return r
}
