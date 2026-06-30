package chat_test

import (
	"testing"

	"github.com/Piuliss/erp-chat/internal/chat"
)

func TestInferVisualizationKPI(t *testing.T) {
	v := chat.InferVisualization([]string{"value"}, [][]interface{}{{42}})
	if v.Type != "kpi" {
		t.Fatalf("expected kpi got %s", v.Type)
	}
}

func TestInferVisualizationBar(t *testing.T) {
	v := chat.InferVisualization(
		[]string{"product", "total"},
		[][]interface{}{{"A", 10}, {"B", 20}},
	)
	if v.Type != "bar" {
		t.Fatalf("expected bar got %s", v.Type)
	}
}
