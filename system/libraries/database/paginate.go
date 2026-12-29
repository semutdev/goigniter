package database

import (
	"github.com/semutdev/goigniter/system/libraries/pagination"
)

// Paginate counts total matching rows, populates dest with the requested page slice
// (when dest != nil), and returns pagination metadata & HTML link helpers.
func (b *Builder) Paginate(page, perPage int, dest any) (*pagination.Result, error) {
	if b.err != nil {
		return nil, b.err
	}

	total, err := b.Count()
	if err != nil {
		return nil, err
	}

	res := pagination.New(pagination.Config{
		Page:      page,
		PerPage:   perPage,
		TotalRows: total,
	})

	if dest == nil {
		return res, nil
	}

	origLimit := b.limitVal
	origOffset := b.offsetVal
	b.limitVal = res.PerPage
	b.offsetVal = res.Offset
	err = b.Get(dest)
	b.limitVal = origLimit
	b.offsetVal = origOffset
	if err != nil {
		return nil, err
	}

	return res, nil
}

// PaginateAll executes Paginate and returns a typed slice []T alongside pagination metadata.
func PaginateAll[T any](b *Builder, page, perPage int) ([]T, *pagination.Result, error) {
	var list []T
	res, err := b.Paginate(page, perPage, &list)
	if err != nil {
		return nil, nil, err
	}
	return list, res, nil
}
