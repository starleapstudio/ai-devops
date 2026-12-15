package boards

import (
	"regexp"
	"strconv"
)

var hashRefPattern = regexp.MustCompile(`(?:^|[^A-Za-z0-9_])#(\d+)\b`)

// ParseHashIDs extracts unique work-item ids mentioned as #123 in text.
func ParseHashIDs(text string) []int64 {
	matches := hashRefPattern.FindAllStringSubmatch(text, -1)
	seen := map[int64]struct{}{}
	var out []int64
	for _, m := range matches {
		if len(m) < 2 {
			continue
		}
		id, err := strconv.ParseInt(m[1], 10, 64)
		if err != nil || id <= 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}
