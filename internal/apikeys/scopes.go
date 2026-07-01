package apikeys

// Integration scopes for M2M API keys.
const (
	ScopeIntegrationBootstrap = "integration:bootstrap"
	ScopeIntegrationToken     = "integration:token"
	ScopeIntegrationEvents    = "integration:events"
	ScopeDataSourceRead       = "datasource:read"
	ScopeDataSourceWrite      = "datasource:write"
	ScopeCatalogRead          = "catalog:read"
	ScopeCatalogWrite         = "catalog:write"
)

var AllScopes = []string{
	ScopeIntegrationBootstrap,
	ScopeIntegrationToken,
	ScopeIntegrationEvents,
	ScopeDataSourceRead,
	ScopeDataSourceWrite,
	ScopeCatalogRead,
	ScopeCatalogWrite,
}

func ValidateScopes(scopes []string) []string {
	allowed := make(map[string]bool, len(AllScopes))
	for _, s := range AllScopes {
		allowed[s] = true
	}
	out := make([]string, 0, len(scopes))
	seen := make(map[string]bool)
	for _, s := range scopes {
		if !allowed[s] || seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	return out
}

func HasScope(scopes []string, required string) bool {
	for _, s := range scopes {
		if s == required {
			return true
		}
	}
	return false
}
