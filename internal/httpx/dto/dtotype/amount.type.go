package dtotype

import (
	"errors"
	"strings"

	"github.com/shopspring/decimal"
)

const (
	AmountMaxSignificantDigits = 15
	AmountMaxDecimals          = 8
	AmountPrecisionExceeded    = "amount-precision-exceeded"
)

var ErrAmountNotNumber = errors.New("amount must be a number")

type Amount struct {
	decimal.Decimal
}

func NewAmount(value decimal.Decimal) Amount {
	return Amount{Decimal: value}
}

func NewOptionalAmount(value *decimal.Decimal) *Amount {
	if value == nil {
		return nil
	}

	amount := NewAmount(*value)

	return &amount
}

func (amount Amount) MarshalJSON() ([]byte, error) {
	return []byte(amount.String()), nil
}

func (amount *Amount) UnmarshalJSON(data []byte) error {
	if len(data) > 0 && data[0] == '"' {
		return ErrAmountNotNumber
	}

	return amount.Decimal.UnmarshalJSON(data)
}

func (amount Amount) IsSafe() bool {
	integers, decimals, _ := strings.Cut(amount.Abs().String(), ".")

	if len(decimals) > AmountMaxDecimals {
		return false
	}

	significant := strings.Trim(integers+decimals, "0")

	return len(significant) <= AmountMaxSignificantDigits
}
