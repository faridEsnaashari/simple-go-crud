package database

import (
	"context"
	"database/sql"
)

type CommonInjects interface {
	GetDatabaseConfigs() Configs
	GetTimeZone() string
	GetHasLog() bool
}

type Module struct {
	commonInjects CommonInjects
	sqlDB         *sql.DB
}

func NewModule(ctx context.Context, commonInjects CommonInjects) (*Module, error) {
	module := &Module{commonInjects: commonInjects}

	sqlDB, err := module.open(ctx)
	if err != nil {
		return nil, err
	}

	module.sqlDB = sqlDB

	if err := module.newGorm(sqlDB); err != nil {
		return nil, err
	}

	return module, nil
}
