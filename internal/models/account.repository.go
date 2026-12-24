package models

import "a.com/test/internal/database"

var AccountRepository = database.NewRepository[Account, UpdateAccount]("accounts")
