package dtotype

type DtoValidationFailed struct {
	Field string `json:"field"`
	Tag   string `json:"tag"`
}

func (dvf DtoValidationFailed) EnumFailed(field string, valids []string) DtoValidationFailed {
	tag := field + " should be: "

	for _, valid := range valids {
		tag += valid + ", "
	}

	return DtoValidationFailed{
		Tag:   tag,
		Field: field,
	}
}
