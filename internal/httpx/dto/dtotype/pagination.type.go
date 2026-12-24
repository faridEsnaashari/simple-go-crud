package dtotype

type PaginationDataResponseDto struct {
	Total int64 `json:"total"`
}

type PaginatedResponseDto[T any] struct {
	Rows           []T                       `json:"rows"`
	PaginationData PaginationDataResponseDto `json:"paginationData"`
}
