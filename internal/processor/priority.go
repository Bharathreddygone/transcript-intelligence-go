package processor

import "transcript-intelligence-go/internal/model"

func AssignPriority(t model.Transcript) string {
	if t.Topic == "Renewal Risk" {
		return "High"
	}

	if t.Sentiment == "Negative" {
		return "High"
	}

	if t.Topic == "Feature Request" || t.Topic == "Engineering Escalation" {
		return "Medium"
	}

	return "Low"
}
