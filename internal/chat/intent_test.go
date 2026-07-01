package chat

import "testing"

func TestClassifyIntentSQL(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"¿Cuántas ventas hubo este mes?", "sql"},
		{"total de stock por producto", "sql"},
		{"ranking top productos", "sql"},
	}
	for _, tc := range cases {
		if got := classifyIntent(tc.in); got != tc.want {
			t.Fatalf("classifyIntent(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestClassifyIntentRAG(t *testing.T) {
	cases := []string{
		"¿Qué dice la política de devoluciones?",
		"definición de margen bruto",
		"procedimiento de cierre de caja",
	}
	for _, in := range cases {
		if got := classifyIntent(in); got != "rag" {
			t.Fatalf("classifyIntent(%q) = %q, want rag", in, got)
		}
	}
}

func TestClassifyIntentHybrid(t *testing.T) {
	in := "¿Cuánto total dice la política de descuentos?"
	if got := classifyIntent(in); got != "hybrid" {
		t.Fatalf("classifyIntent(%q) = %q, want hybrid", in, got)
	}
}

func TestClassifyIntentClarify(t *testing.T) {
	if got := classifyIntent("hola equipo"); got != "clarify" {
		t.Fatalf("expected clarify got %s", got)
	}
}
