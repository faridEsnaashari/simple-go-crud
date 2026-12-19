package bootstrap

import (
	"context"
	"os"

	"github.com/joho/godotenv"

	"a.com/test/internal/auth"
	"a.com/test/internal/common"
	"a.com/test/internal/database"
	logx "a.com/test/internal/httpx/logs"
	"a.com/test/internal/httpx/middlewares"
	"a.com/test/internal/unit"
	"a.com/test/internal/user"
)

type Modules struct {
	CommonModule     *common.Module
	DatabaseModule   *database.Module
	UserModule       *user.Module
	UnitModule       *unit.Module
	AuthModule       *auth.Module
	MiddlewareModule *middlewares.Module
}

func BootStrap() *Modules {
	logx.InitLogger()

	if err := godotenv.Load(); err != nil {
		logx.Error("MAIN_ENV_EXCEPTION", "err", err)
	}

	commonModule, commonErr := common.NewModule()
	if commonErr != nil {
		logx.Error("MAIN_CONFIG_ERROR", "err", commonErr)
		os.Exit(1)
	}

	ctx := context.Background()

	databaseModule, dbErr := database.NewModule(ctx, commonModule)
	if dbErr != nil {
		logx.Error("MAIN_DATABASE_ERROR", "err", dbErr)
		os.Exit(1)
	}

	authModule := auth.NewModule(commonModule)
	userModule := user.NewModule()
	unitModule := unit.NewModule()
	middlewareModule := middlewares.NewModule(authModule)

	return &Modules{
		CommonModule:     commonModule,
		DatabaseModule:   databaseModule,
		UserModule:       userModule,
		UnitModule:       unitModule,
		AuthModule:       authModule,
		MiddlewareModule: middlewareModule,
	}
}
