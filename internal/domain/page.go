package domain

import "fmt"

// The bounds of a page of a list.
const (
	DefaultLimit = 50
	MaxLimit     = 200
)

// Page selects which matches of a list to return.
type Page struct {
	Limit  int
	Offset int
}

// NewPage checks the requested page; a nil value takes its default.
func NewPage(limit, offset *int) (Page, error) {
	page := Page{Limit: DefaultLimit}
	v := &validator{}
	if limit != nil {
		page.Limit = *limit
		if page.Limit < 1 || page.Limit > MaxLimit {
			v.add("limit", fmt.Sprintf("must be between 1 and %d", MaxLimit))
		}
	}
	if offset != nil {
		page.Offset = *offset
		if page.Offset < 0 {
			v.add("offset", "must not be negative")
		}
	}
	if err := v.err(); err != nil {
		return Page{}, err
	}
	return page, nil
}
