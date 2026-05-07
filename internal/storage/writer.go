package storage

import (
	"encoding/csv"
	"os"
	"strconv"

	"transcript-intelligence-go/internal/model"
)

func WriteProcessedTranscripts(filePath string, transcripts []model.Transcript) error {
	file, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	writer.Write([]string{
		"transcript_id",
		"call_type",
		"customer_name",
		"topic",
		"sentiment",
		"priority",
		"text",
	})

	for _, t := range transcripts {
		writer.Write([]string{
			t.ID,
			t.CallType,
			t.CustomerName,
			t.Topic,
			t.Sentiment,
			t.Priority,
			t.Text,
		})
	}

	return nil
}

func WriteSummary(filePath string, summary map[string]int) error {
	file, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	writer.Write([]string{"category", "count"})

	for category, count := range summary {
		writer.Write([]string{
			category,
			strconv.Itoa(count),
		})
	}

	return nil
}
