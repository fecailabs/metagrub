package docmeta

import (
	"regexp"
	"sort"
)

var emailPattern = regexp.MustCompile(`[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}`)

func ExtractEmails(text string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, hit := range emailPattern.FindAllString(text, -1) {
		if seen[hit] {
			continue
		}
		seen[hit] = true
		out = append(out, hit)
	}
	sort.Strings(out)
	return out
}
