package cli

import (
	"cmp"
	"slices"
)

// mergeByTime orders rows from several accounts by at (Unix milliseconds,
// 0 when a row has no time), newest first unless asc, rows without a time
// last, and keeps limit of them.
func mergeByTime[T any](rows []T, at func(T) int64, asc bool, limit int) []T {
	slices.SortStableFunc(rows, func(a, b T) int {
		x, y := at(a), at(b)
		switch {
		case x == y:
			return 0
		case x == 0:
			return 1
		case y == 0:
			return -1
		case asc:
			return cmp.Compare(x, y)
		}
		return cmp.Compare(y, x)
	})
	if limit > 0 && len(rows) > limit {
		rows = rows[:limit]
	}
	return rows
}
