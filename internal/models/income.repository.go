package models

import "a.com/test/internal/database"

var IncomeRepository = database.NewRepository[Income, UpdateIncome]("incomes")
