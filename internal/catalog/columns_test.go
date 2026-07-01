package catalog

import (
	"encoding/json"
	"testing"
)

func TestFilterColumnsForNL(t *testing.T) {
	raw := json.RawMessage(`[
		{"name":"id","data_type":"uuid","include_in_queries":true},
		{"name":"secret","data_type":"text","include_in_queries":false},
		{"name":"total","data_type":"numeric","business_name":"Total","description":"Importe"}
	]`)
	cols := filterColumnsForNL(raw)
	if len(cols) != 2 {
		t.Fatalf("expected 2 columns, got %d", len(cols))
	}
	if cols[0].Name != "id" || cols[1].Name != "total" {
		t.Fatalf("unexpected columns: %+v", cols)
	}
	line := formatEntitySchemaLine(Entity{
		SchemaName:   "public",
		TableName:    "sales",
		BusinessName: "Ventas",
		Description:  "Cabecera",
		Columns:      raw,
	})
	if !containsSubstr(line, "Total") {
		t.Fatalf("schema line should include Total: %s", line)
	}
	if containsSubstr(line, "secret") {
		t.Fatalf("schema line should exclude secret: %s", line)
	}
}

func containsSubstr(s, sub string) bool {
	return len(sub) == 0 || (len(s) >= len(sub) && indexOf(s, sub) >= 0)
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
