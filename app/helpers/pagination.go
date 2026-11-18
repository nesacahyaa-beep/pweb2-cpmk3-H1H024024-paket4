package helpers

import "math"

type Pagination struct {
	Page       int
	PerPage    int
	TotalRows  int64
	TotalPages int
	HasPrev    bool
	HasNext    bool
	PrevPage   int
	NextPage   int
	Pages      []int
}

func BuildPagination(page int, perPage int, totalRows int64) Pagination {
	if page < 1 {
		page = 1
	}
	totalPages := int(math.Ceil(float64(totalRows) / float64(perPage)))
	if totalPages < 1 {
		totalPages = 1
	}
	if page > totalPages {
		page = totalPages
	}

	var pages []int
	for i := 1; i <= totalPages; i++ {
		pages = append(pages, i)
	}

	return Pagination{
		Page:       page,
		PerPage:    perPage,
		TotalRows:  totalRows,
		TotalPages: totalPages,
		HasPrev:    page > 1,
		HasNext:    page < totalPages,
		PrevPage:   page - 1,
		NextPage:   page + 1,
		Pages:      pages,
	}
}