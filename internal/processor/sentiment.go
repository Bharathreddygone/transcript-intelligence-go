package processor

import "strings"

var positiveWords = []string{
	"happy", "great", "good", "helpful", "resolved", "satisfied", "improved", "excellent",
}

var negativeWords = []string{
	"angry", "frustrated", "bad", "issue", "problem", "cancel", "slow", "failed", "expensive", "timeout",
}

func AnalyzeSentiment(text string) string {
	positiveCount := 0
	negativeCount := 0

	for _, word := range positiveWords {
		if strings.Contains(text, word) {
			positiveCount++
		}
	}

	for _, word := range negativeWords {
		if strings.Contains(text, word) {
			negativeCount++
		}
	}

	if negativeCount > positiveCount {
		return "Negative"
	}

	if positiveCount > negativeCount {
		return "Positive"
	}

	return "Neutral"
}
