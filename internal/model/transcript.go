package model

type Transcript struct {
	ID           string
	CallType     string
	CustomerName string
	Text         string
	CleanText    string
	Topic        string
	Sentiment    string
	Priority     string
}
