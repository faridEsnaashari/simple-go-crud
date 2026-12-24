package dtotype

type DtoValidationFailed struct {
	Field string `json:"field"`
	Tag   string `json:"tag"`
}
