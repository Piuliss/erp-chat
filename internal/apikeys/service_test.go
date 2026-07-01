package apikeys

import "testing"

func TestValidateScopes(t *testing.T) {
	got := ValidateScopes([]string{"datasource:write", "invalid", "datasource:write"})
	if len(got) != 1 || got[0] != ScopeDataSourceWrite {
		t.Fatalf("unexpected %v", got)
	}
}

func TestHasScope(t *testing.T) {
	if !HasScope([]string{ScopeCatalogWrite}, ScopeCatalogWrite) {
		t.Fatal("expected true")
	}
	if HasScope([]string{ScopeCatalogRead}, ScopeCatalogWrite) {
		t.Fatal("expected false")
	}
}

func TestParsePresentedKey(t *testing.T) {
	prefix, err := parsePresentedKey("erp_abc123.secretpart")
	if err != nil || prefix != "abc123" {
		t.Fatalf("prefix=%s err=%v", prefix, err)
	}
	if _, err := parsePresentedKey("lumi_x.y"); err == nil {
		t.Fatal("expected error for non-erp prefix")
	}
}
