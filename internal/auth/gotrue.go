package auth

import (
	"net/http"
	"strings"
)

// GoTrueValidator documents JWT validation against Supabase GoTrue.
// MVP uses the same HS256 secret/issuer configured in docker-compose (GOTRUE_JWT_SECRET, GOTRUE_JWT_ISSUER).
// Tokens issued by GoTrue or by POST /api/v1/auth/login share Claims shape (tenant_id, role, email).

func ExtractBearerToken(r *http.Request) (string, bool) {
	h := r.Header.Get("Authorization")
	if h == "" {
		return "", false
	}
	return strings.TrimPrefix(h, "Bearer "), true
}

func GoTrueConfigured(gotrueURL string) bool {
	return strings.TrimSpace(gotrueURL) != ""
}
