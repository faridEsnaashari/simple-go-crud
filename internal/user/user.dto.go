package user

type RelatedUserUserResponseDto struct {
	ID   int    `json:"id,omitempty"`
	Name string `json:"name,omitempty"`
}

type RelatedUserResponseDto = []RelatedUserUserResponseDto
