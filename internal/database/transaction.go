package database

import (
	"context"

	"gorm.io/gorm"
)

func WithTransaction(ctx context.Context, fn func(tx *gorm.DB) error) error {
	err := GetTradtionalRepo(nil).WithContext(ctx).Transaction(fn)
	if err != nil {
		return CreateGromError(err)
	}

	return nil
}
