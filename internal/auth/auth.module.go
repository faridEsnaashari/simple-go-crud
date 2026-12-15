package auth

type CommonInjects interface {
	GetAuthConfigs() Configs
}

type Module struct {
	commonInjects CommonInjects
}

func NewModule(commonInjects CommonInjects) *Module {
	return &Module{commonInjects: commonInjects}
}
