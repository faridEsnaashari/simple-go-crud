package models

import "a.com/test/internal/database"

var BankRepository = database.NewRepository[Bank, UpdateBank]("banks")
