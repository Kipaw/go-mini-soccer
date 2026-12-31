package util

import (
	"slices"
	"strings"
)

func BuildSort(column, order *string, allowed ...string) string {
	if column == nil || !slices.Contains(allowed, *column) {
		return "created_at desc"
	}
	if order != nil && strings.EqualFold(*order, "asc") {
		return *column + " asc"
	}
	return *column + " desc"
}
