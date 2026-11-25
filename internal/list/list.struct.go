package list

import (
	"time"

	"a.com/test/internal/item"
)

type ListStatus string

const (
	ListStatusCreated    ListStatus = "created"
	ListStatusInProgress ListStatus = "inProgress"
	ListStatusDone       ListStatus = "done"
)

type List struct {
	ID        int        `json:"id"`
	Title     string     `json:"title"`
	Status    ListStatus `json:"status"`
	ItemId    *int       `json:"itemId"`
	Item      *item.Item `json:"item,omitempty" gorm:"foreignKey:ItemId;references:ID"`
	CreatedAt time.Time  `json:"createdAt"`
	UpdatedAt time.Time  `json:"updatedAt"`
}

type UpdateList struct {
	Title  *string     `json:"title"`
	Status *ListStatus `json:"status"`
}

func (ul UpdateList) ParseForUpdate() map[string]any {
	r := make(map[string]any)

	if ul.Status != nil {
		r["status"] = *ul.Status
	}

	if ul.Title != nil {
		r["title"] = *ul.Title
	}

	return r
}
