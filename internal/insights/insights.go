package insights

import "transcript-intelligence-go/internal/model"

func GenerateTopicSummary(transcripts []model.Transcript) map[string]int {
	summary := make(map[string]int)

	for _, t := range transcripts {
		key := t.CallType + " | " + t.Topic
		summary[key]++
	}

	return summary
}

func GenerateSentimentSummary(transcripts []model.Transcript) map[string]int {
	summary := make(map[string]int)

	for _, t := range transcripts {
		key := t.CallType + " | " + t.Sentiment
		summary[key]++
	}

	return summary
}

func GetHighRiskTranscripts(transcripts []model.Transcript) []model.Transcript {
	var highRisk []model.Transcript

	for _, t := range transcripts {
		if t.Priority == "High" {
			highRisk = append(highRisk, t)
		}
	}

	return highRisk
}
