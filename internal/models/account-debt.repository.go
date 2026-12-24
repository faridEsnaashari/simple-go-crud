package models

import "a.com/test/internal/database"

var AccountDebtRepository = database.NewRepository[AccountDebt, UpdateAccountDebt]("account_debts")
