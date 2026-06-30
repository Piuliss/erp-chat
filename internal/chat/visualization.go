package chat

import (
	"strings"
)

func InferVisualization(columns []string, rows [][]interface{}) *VizSpec {
	if len(columns) == 0 || len(rows) == 0 {
		return &VizSpec{Type: "table"}
	}
	measureIdx := -1
	dimIdx := 0
	for i, col := range columns {
		lower := strings.ToLower(col)
		if measureIdx < 0 && (strings.Contains(lower, "total") || strings.Contains(lower, "count") || strings.Contains(lower, "qty") || strings.Contains(lower, "amount") || strings.Contains(lower, "sum")) {
			measureIdx = i
			continue
		}
		if dimIdx == 0 && i != measureIdx {
			dimIdx = i
		}
	}
	if measureIdx < 0 && len(columns) >= 2 {
		measureIdx = len(columns) - 1
		dimIdx = 0
	}
	if measureIdx == dimIdx {
		return &VizSpec{Type: "table"}
	}
	vizType := "bar"
	if dimIdx >= 0 && dimIdx < len(columns) {
		col := strings.ToLower(columns[dimIdx])
		if strings.Contains(col, "day") || strings.Contains(col, "date") || strings.Contains(col, "month") {
			vizType = "line"
		}
	}
	if len(rows) == 1 && len(columns) == 1 {
		return &VizSpec{Type: "kpi", Spec: map[string]interface{}{"column": columns[0], "value": rows[0][0]}}
	}
	return &VizSpec{
		Type: vizType,
		Spec: map[string]interface{}{
			"dimension": columns[dimIdx],
			"measure":   columns[measureIdx],
		},
	}
}

func parseLatencySummary(summary string) int {
	idx := strings.Index(summary, "ms")
	if idx <= 0 {
		return 0
	}
	start := idx - 1
	for start >= 0 && summary[start] >= '0' && summary[start] <= '9' {
		start--
	}
	n := 0
	for i := start + 1; i < idx; i++ {
		n = n*10 + int(summary[i]-'0')
	}
	return n
}
