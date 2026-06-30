package lumi

// AllowedTables maps Lumi permission keys to analytics views/tables the user may query.
var AllowedTables = map[string][]string{
	"view_sales":     {"lumi_analytics.v_sales_daily", "lumi_analytics.v_sales_by_product", "lumi_analytics.v_sales_summary"},
	"view_stock":     {"lumi_analytics.v_stock_current"},
	"view_cashflow":  {"lumi_analytics.v_cash_register_summary"},
	"view_pharmacy":  {"lumi_analytics.v_pharmacy_expiring"},
}

// ResolveAllowedTables returns qualified table keys allowed for the given permissions.
// Empty permissions means no restriction (dashboard / dev).
func ResolveAllowedTables(permissions []string) map[string]bool {
	if len(permissions) == 0 {
		return nil
	}
	out := make(map[string]bool)
	for _, p := range permissions {
		for _, t := range AllowedTables[p] {
			out[t] = true
			if idx := len(t); idx > 0 {
				parts := splitTable(t)
				if len(parts) == 2 {
					out[parts[1]] = true
				}
			}
		}
	}
	return out
}

func splitTable(qualified string) []string {
	for i := 0; i < len(qualified); i++ {
		if qualified[i] == '.' {
			return []string{qualified[:i], qualified[i+1:]}
		}
	}
	return []string{qualified}
}

// RoleFromPermissions picks a coarse role for JWT claims.
func RoleFromPermissions(permissions []string) string {
	if len(permissions) == 0 {
		return "analyst"
	}
	for _, p := range permissions {
		if p == "view_sales" || p == "view_stock" {
			return "analyst"
		}
	}
	return "viewer"
}

type BootstrapRequest struct {
	Name string `json:"name"`
	Slug string `json:"slug"`
}
