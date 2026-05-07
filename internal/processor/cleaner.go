package processor

import (
	"regexp"
	"strings"
)

func CleanText(text string) string {
	text = strings.ToLower(text)

	re := regexp.MustCompile(`[^a-zA-Z0-9\s]+`)
	text = re.ReplaceAllString(text, "")

	space := regexp.MustCompile(`\s+`)
	text = space.ReplaceAllString(text, " ")

	return strings.TrimSpace(text)
}
