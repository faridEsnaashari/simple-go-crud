package models

import "a.com/test/internal/database"

var UncompletePaymentRepository = database.NewRepository[UncompletePayment, UpdateUncompletePayment](
	"uncomplete_payments",
)
