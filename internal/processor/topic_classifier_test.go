package processor

import "testing"

func TestClassifyTopicTechnicalIssue(t *testing.T) {
	text := "customer reported login error and dashboard timeout"

	topic := ClassifyTopic(text)

	if topic != "Technical Issue / Bug" {
		t.Errorf("expected Technical Issue / Bug, got %s", topic)
	}
}

func TestClassifyTopicRenewalRisk(t *testing.T) {
	text := "customer may cancel renewal because competitor is cheaper"

	topic := ClassifyTopic(text)

	if topic != "Renewal Risk" {
		t.Errorf("expected Renewal Risk, got %s", topic)
	}
}
