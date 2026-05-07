package storage

import (
	"encoding/csv"
	"os"

	"transcript-intelligence-go/internal/model"
)

func ReadTranscripts(filePath string) ([]model.Transcript, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.FieldsPerRecord = -1

	records, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}

	var transcripts []model.Transcript

	for i, row := range records {
		if i == 0 {
			continue
		}

		if len(row) < 4 {
			continue
		}

		transcripts = append(transcripts, model.Transcript{
			ID:           row[0],
			CallType:     row[1],
			CustomerName: row[2],
			Text:         row[3],
		})
	}

	return transcripts, nil
}
