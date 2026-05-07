package processor

import "strings"

var topicKeywords = map[string][]string{
	"Technical Issue / Bug": {
		"error", "bug", "not working", "failed", "crash", "timeout", "dashboard", "login", "slow api",
	},
	"Billing Issue": {
		"invoice", "billing", "payment", "charge", "subscription", "refund",
	},
	"Feature Request": {
		"feature", "request", "need", "would like", "missing", "enhancement", "integration",
	},
	"Renewal Risk": {
		"renewal", "cancel", "competitor", "too expensive", "not renew", "churn",
	},
	"Adoption Discussion": {
		"usage", "adoption", "training", "onboarding", "enablement",
	},
	"Engineering Escalation": {
		"root cause", "hotfix", "incident", "escalation", "production issue",
	},
	"Product Planning": {
		"roadmap", "priority", "sprint", "planning", "release",
	},
}

func ClassifyTopic(text string) string {
	bestTopic := "General Discussion"
	highestScore := 0

	for topic, keywords := range topicKeywords {
		score := 0

		for _, keyword := range keywords {
			if strings.Contains(text, keyword) {
				score++
			}
		}

		if score > highestScore {
			highestScore = score
			bestTopic = topic
		}
	}

	return bestTopic
}
