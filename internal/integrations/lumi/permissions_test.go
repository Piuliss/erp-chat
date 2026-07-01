package lumi

import "testing"

func TestResolveAllowedTablesEmptyPerms(t *testing.T) {
	if got := ResolveAllowedTables(nil); got != nil {
		t.Fatalf("expected nil map for empty permissions, got %v", got)
	}
}

func TestResolveAllowedTablesSales(t *testing.T) {
	got := ResolveAllowedTables([]string{"view_sales"})
	if !got["lumi_analytics.v_sales_daily"] {
		t.Fatal("expected v_sales_daily")
	}
	if !got["v_sales_daily"] {
		t.Fatal("expected short table name alias")
	}
}

func TestResolveAllowedTablesPharmacy(t *testing.T) {
	got := ResolveAllowedTables([]string{"view_pharmacy"})
	if !got["lumi_analytics.v_pharmacy_expiring"] {
		t.Fatal("expected pharmacy view")
	}
}

func TestRoleFromPermissions(t *testing.T) {
	if RoleFromPermissions(nil) != "analyst" {
		t.Fatal("empty perms should be analyst")
	}
	if RoleFromPermissions([]string{"view_pharmacy"}) != "viewer" {
		t.Fatal("pharmacy-only should be viewer")
	}
	if RoleFromPermissions([]string{"view_sales"}) != "analyst" {
		t.Fatal("view_sales should be analyst")
	}
}
