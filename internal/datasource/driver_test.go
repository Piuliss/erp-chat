package datasource

import "testing"

func TestBuildConnStringOmitsSearchPath(t *testing.T) {
	cs := BuildConnString("pgbouncer", 6432, "adminease_prod", "user", "pass", "disable")
	if cs == "" {
		t.Fatal("empty conn string")
	}
	if contains(cs, "search_path") {
		t.Fatalf("connection string must not include search_path for PgBouncer compatibility: %s", cs)
	}
}

func TestBuildSetSearchPathSQL(t *testing.T) {
	sql, err := buildSetSearchPathSQL("public, lumi_analytics")
	if err != nil {
		t.Fatal(err)
	}
	if sql != `SET search_path TO "public", "lumi_analytics"` {
		t.Fatalf("unexpected SQL: %s", sql)
	}
}

func contains(s, sub string) bool {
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
