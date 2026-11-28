package database

import (
	"errors"

	"gorm.io/gorm"
)

var (
	ErrGormNotFound   = errors.New("record not found")
	ErrGormForeignKey = errors.New("foreign key")
)

func CreateGromError(err error) error {
	if err == gorm.ErrRecordNotFound {
		return ErrGormNotFound
	}

	if err == gorm.ErrForeignKeyViolated {
		return ErrGormForeignKey
	}
	return err
}
