package domain

type Page[T any] struct {
	Items      []*T
	PageNumber int
	PageSize   int
	TotalItems int
	TotalPages int
}

type PaginatedQuery[T any] struct {
	Request    T
	PageNumber int
	PageSize   int
	SortKey    string
	Desc       bool
}
