package dtotype

import (
	"time"
)

const DateTimeLayout = "2006-01-02 15:04:05"

func FormatDateTime(value time.Time, location *time.Location) string {
	return value.In(location).Format(DateTimeLayout)
}

func FormatOptionalDateTime(value *time.Time, location *time.Location) *string {
	if value == nil {
		return nil
	}

	formatted := FormatDateTime(*value, location)

	return &formatted
}
