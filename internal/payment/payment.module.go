package payment

import (
	"fmt"
	"time"
)

type CommonInjects interface {
	GetTimeZone() string
}

type Module struct {
	commonInjects CommonInjects
	location      *time.Location
}

func NewModule(commonInjects CommonInjects) (*Module, error) {
	location, err := time.LoadLocation(commonInjects.GetTimeZone())
	if err != nil {
		return nil, fmt.Errorf("payment module time zone: %w", err)
	}

	return &Module{
		commonInjects: commonInjects,
		location:      location,
	}, nil
}
