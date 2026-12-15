package pipelines

import "strings"

// LabelsMatch reports whether agentLabels cover every required label.
// Empty required means any agent may claim the job.
func LabelsMatch(required, have []string) bool {
	if len(required) == 0 {
		return true
	}
	set := map[string]struct{}{}
	for _, l := range have {
		set[strings.TrimSpace(l)] = struct{}{}
	}
	for _, r := range required {
		r = strings.TrimSpace(r)
		if r == "" {
			continue
		}
		if _, ok := set[r]; !ok {
			return false
		}
	}
	return true
}
