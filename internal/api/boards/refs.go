package boards

import domainboards "github.com/starleapstudio/ai-devops/internal/api/domain/boards"

// ParseHashIDs extracts unique work-item ids mentioned as #123 in text.
func ParseHashIDs(text string) []int64 {
	return domainboards.ParseHashIDs(text)
}
