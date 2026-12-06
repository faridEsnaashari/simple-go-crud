package bootstrap

import (
	"context"
	"os"

	"github.com/joho/godotenv"

	"a.com/test/internal/database"
	logx "a.com/test/internal/httpx/logs"
)

func BootStrap() {
	logx.InitLogger()

	if err := godotenv.Load(); err != nil {
		logx.Error("MAIN_ENV_EXCEPTION", "err", err)
	}

	ctx := context.Background()

	db, dbErr := database.Open(ctx)
	if dbErr != nil {
		logx.Error("MAIN_DATABASE_ERROR", "err", dbErr)
		os.Exit(1)
	}

	if _, gormErr := database.NewGorm(db); gormErr != nil {
		logx.Error("MAIN_DATABASE_GORM_ERROR", "err", gormErr)
		os.Exit(1)
	}
}
