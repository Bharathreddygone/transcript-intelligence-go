package main

import (
	"fmt"
	"log"

	"transcript-intelligence-go/internal/insights"
	"transcript-intelligence-go/internal/processor"
	"transcript-intelligence-go/internal/storage"
)

func main() {
	transcripts, err := storage.ReadTranscripts("data/transcripts.csv")
	if err != nil {
		log.Fatal("failed to read transcripts:", err)
	}

	for i := range transcripts {
		transcripts[i].CleanText = processor.CleanText(transcripts[i].Text)
		transcripts[i].Topic = processor.ClassifyTopic(transcripts[i].CleanText)
		transcripts[i].Sentiment = processor.AnalyzeSentiment(transcripts[i].CleanText)
		transcripts[i].Priority = processor.AssignPriority(transcripts[i])
	}

	topicSummary := insights.GenerateTopicSummary(transcripts)
	sentimentSummary := insights.GenerateSentimentSummary(transcripts)
	highRisk := insights.GetHighRiskTranscripts(transcripts)

	err = storage.WriteProcessedTranscripts("output/processed_transcripts.csv", transcripts)
	if err != nil {
		log.Fatal("failed to write processed transcripts:", err)
	}

	err = storage.WriteSummary("output/topic_summary.csv", topicSummary)
	if err != nil {
		log.Fatal("failed to write topic summary:", err)
	}

	err = storage.WriteSummary("output/sentiment_summary.csv", sentimentSummary)
	if err != nil {
		log.Fatal("failed to write sentiment summary:", err)
	}

	err = storage.WriteProcessedTranscripts("output/high_risk_transcripts.csv", highRisk)
	if err != nil {
		log.Fatal("failed to write high-risk transcripts:", err)
	}

	fmt.Println("Transcript Intelligence pipeline completed successfully.")
	fmt.Println("Total transcripts processed:", len(transcripts))
	fmt.Println("High-risk transcripts:", len(highRisk))
}
