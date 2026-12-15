package database

import (
	"database/sql"
	"fmt"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var repo *gorm.DB

func (module *Module) newGorm(sqlDB *sql.DB) error {
	log := logger.Default.LogMode(logger.Error)

	if module.commonInjects.GetHasLog() {
		log = logger.Default.LogMode(logger.Info)
	}

	initDb, err := gorm.Open(mysql.New(mysql.Config{Conn: sqlDB}), &gorm.Config{
		Logger:                 log,
		TranslateError:         true,
		SkipDefaultTransaction: true,
	})
	if err != nil {
		return fmt.Errorf("open gorm: %w", err)
	}

	repo = initDb

	return nil
}

func GetTradtionalRepo(tx *gorm.DB) *gorm.DB {
	if tx != nil {
		return tx
	}

	return repo
}

func GetRepo[T any](tx *gorm.DB) gorm.Interface[T] {
	return gorm.G[T](GetTradtionalRepo(tx))
}
