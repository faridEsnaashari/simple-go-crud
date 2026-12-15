package common

import (
	"a.com/test/internal/auth"
	"a.com/test/internal/database"
)

type Module struct {
	MainConfigs     Configs
	AuthConfigs     auth.Configs
	DatabaseConfigs database.Configs
}

func NewModule() (*Module, error) {
	databaseConfigs, err := database.GetConfigs()
	if err != nil {
		return nil, err
	}

	authConfigs, err := auth.GetConfigs()
	if err != nil {
		return nil, err
	}

	return &Module{
		MainConfigs:     GetConfigs(),
		AuthConfigs:     authConfigs,
		DatabaseConfigs: databaseConfigs,
	}, nil
}

func (module *Module) GetAuthConfigs() auth.Configs {
	return module.AuthConfigs
}

func (module *Module) GetDatabaseConfigs() database.Configs {
	return module.DatabaseConfigs
}

func (module *Module) GetTimeZone() string {
	return module.MainConfigs.TimeZone
}

func (module *Module) GetHasLog() bool {
	return module.MainConfigs.HasLog
}
