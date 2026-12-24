package models

import "a.com/test/internal/database"

var PaymentRepository = database.NewRepository[Payment, UpdatePayment]("payments")
