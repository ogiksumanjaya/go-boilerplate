package dto

import (
	"math"
	"net/http"
	"strconv"

	"github.com/gixtech/go-boilerplate/pkg/response"
)

// PaginationParams standardizes fetching list parameters (page, limit, order, sort, search).
type PaginationParams struct {
	Page   int
	Limit  int
	Sort   string
	Order  string // "asc" or "desc"
	Search string // generic text search
}

// PaginatedResponse holds only the items — meta goes in the Envelope level.
type PaginatedResponse[T any] struct {
	Items []T `json:"items"`
}

// ParsePagination populates fields from http query parameters.
func ParsePagination(r *http.Request) PaginationParams {
	q := r.URL.Query()

	p := PaginationParams{
		Page:   1,
		Limit:  10,
		Sort:   q.Get("sort"),
		Order:  q.Get("order"),
		Search: q.Get("search"),
	}

	if p.Sort == "" {
		p.Sort = "id"
	}
	if p.Order != "asc" && p.Order != "desc" {
		p.Order = "desc"
	}

	if pageStr := q.Get("page"); pageStr != "" {
		if pageVal, err := strconv.Atoi(pageStr); err == nil && pageVal > 0 {
			p.Page = pageVal
		}
	}
	if limitStr := q.Get("limit"); limitStr != "" {
		if limitVal, err := strconv.Atoi(limitStr); err == nil && limitVal > 0 && limitVal <= 100 {
			p.Limit = limitVal
		}
	}

	return p
}

// NewPaginated returns items and pagination metadata separately.
func NewPaginated[T any](items []T, total int64, params PaginationParams) (PaginatedResponse[T], *response.Meta) {
	return PaginatedResponse[T]{Items: items},
		&response.Meta{
			Page:       params.Page,
			Limit:      params.Limit,
			TotalItems: total,
			TotalPages: int(math.Ceil(float64(total) / float64(params.Limit))),
		}
}
