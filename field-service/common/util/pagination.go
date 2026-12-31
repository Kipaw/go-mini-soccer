package util

import (
	"math"
	"strconv"
)

type PaginationParam struct {
	Count int64
	Page  int
	Limit int
	Data  any
}

type PaginationResult struct {
	TotalPage    int   `json:"totalPage"`
	TotalData    int64 `json:"totalData"`
	NextPage     *int  `json:"nextPage"`
	PreviousPage *int  `json:"previousPage"`
	Page         int   `json:"page"`
	Limit        int   `json:"limit"`
	Data         any   `json:"data"`
}

func GeneratePagination(param PaginationParam) PaginationResult {
	totalPage := 0
	if param.Limit > 0 {
		totalPage = int(math.Ceil(float64(param.Count) / float64(param.Limit)))
	}

	result := PaginationResult{
		TotalPage: totalPage,
		TotalData: param.Count,
		Page:      param.Page,
		Limit:     param.Limit,
		Data:      param.Data,
	}
	if param.Page < totalPage {
		next := param.Page + 1
		result.NextPage = &next
	}
	if param.Page > 1 {
		previous := param.Page - 1
		result.PreviousPage = &previous
	}
	return result
}

func RupiahFormat(amount *float64) string {
	var value int64
	if amount != nil {
		value = int64(math.Round(*amount))
	}

	text := strconv.FormatInt(value, 10)
	for i := len(text) - 3; i > 0; i -= 3 {
		text = text[:i] + "." + text[i:]
	}
	return "Rp " + text
}
