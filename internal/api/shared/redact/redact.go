package redact

import "strings"

const placeholder = "***"

// Secrets replaces every occurrence of each secret value in text with ***.
// Empty or whitespace-only secrets are skipped. Longer values are applied first
// to avoid partial overlaps leaving fragments.
func Secrets(text string, secrets []string) string {
	if text == "" || len(secrets) == 0 {
		return text
	}
	vals := make([]string, 0, len(secrets))
	for _, s := range secrets {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		vals = append(vals, s)
	}
	if len(vals) == 0 {
		return text
	}
	// Sort by descending length (simple insertion — N is tiny).
	for i := 1; i < len(vals); i++ {
		j := i
		for j > 0 && len(vals[j-1]) < len(vals[j]) {
			vals[j-1], vals[j] = vals[j], vals[j-1]
			j--
		}
	}
	out := text
	for _, v := range vals {
		if strings.Contains(out, v) {
			out = strings.ReplaceAll(out, v, placeholder)
		}
	}
	return out
}
