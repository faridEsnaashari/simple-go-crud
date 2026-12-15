package database

import "context"

type CommonInjects interface {
	GetDatabaseConfigs() Configs
	GetTimeZone() string
	GetHasLog() bool
}

type Module struct {
	commonInjects CommonInjects
}

func NewModule(ctx context.Context, commonInjects CommonInjects) (*Module, error) {
	module := &Module{commonInjects: commonInjects}

	sqlDB, err := module.open(ctx)
	if err != nil {
		return nil, err
	}

	if err := module.newGorm(sqlDB); err != nil {
		return nil, err
	}

	return module, nil
}
