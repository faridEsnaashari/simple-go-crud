package database

import (
	"errors"

	"gorm.io/gorm"
)

var ErrGormNotFound = errors.New("record not found")

func CreateGromError(err error) error {
	if err == gorm.ErrRecordNotFound {
		return ErrGormNotFound
	}
	return err
}
