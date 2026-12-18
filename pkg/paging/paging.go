// Package paging is offset paging for lists that belong to one owner (my orders,
// my tickets): small, so OFFSET is fine and the token is just the offset.
// Lists across everyone (users, audit log) use keyset tokens instead.
package paging

import "strconv"

// Parse returns the page size to show (def when unset, never above max) and the
// offset the token points at. Query size+1 rows so Next can tell if more follow.
func Parse(token string, size, def, max int32) (limit, offset int) {
	if size <= 0 {
		size = def
	}
	if size > max {
		size = max
	}
	n, err := strconv.Atoi(token)
	if err != nil || n < 0 {
		n = 0
	}
	return int(size), n
}

// Next is the token for the page after this one, or "" on the last page.
// got is the number of rows fetched (limit+1 when more follow).
func Next(offset, limit, got int) string {
	if got <= limit {
		return ""
	}
	return strconv.Itoa(offset + limit)
}
