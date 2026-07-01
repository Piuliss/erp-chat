package auth

import (
	"context"
	"net/http"

	"github.com/google/uuid"

	"github.com/Piuliss/erp-chat/internal/apikeys"
)

type integrationKey struct{}

type IntegrationAuth struct {
	KeyID    uuid.UUID
	TenantID *uuid.UUID
	Scopes   []string
	Platform bool
}

func WithIntegrationAuth(ctx context.Context, auth IntegrationAuth) context.Context {
	return context.WithValue(ctx, integrationKey{}, auth)
}

func IntegrationAuthFromContext(ctx context.Context) (IntegrationAuth, bool) {
	v := ctx.Value(integrationKey{})
	if v == nil {
		return IntegrationAuth{}, false
	}
	a, ok := v.(IntegrationAuth)
	return a, ok
}

func HasIntegrationScope(ctx context.Context, scope string) bool {
	a, ok := IntegrationAuthFromContext(ctx)
	if !ok {
		return false
	}
	return apikeys.HasScope(a.Scopes, scope)
}

func IntegrationTenantID(ctx context.Context) (uuid.UUID, bool) {
	a, ok := IntegrationAuthFromContext(ctx)
	if !ok || a.TenantID == nil {
		return uuid.Nil, false
	}
	return *a.TenantID, true
}

// IntegrationMiddleware authenticates M2M requests via API key (erp_*) or legacy platform header.
func IntegrationMiddleware(verify func(r *http.Request) (IntegrationAuth, error), legacyPlatform func(r *http.Request) bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if legacyPlatform != nil && legacyPlatform(r) {
				ctx := WithIntegrationAuth(r.Context(), IntegrationAuth{
					Platform: true,
					Scopes:   apikeys.AllScopes,
				})
				next.ServeHTTP(w, r.WithContext(ctx))
				return
			}
			authCtx, err := verify(r)
			if err != nil {
				http.Error(w, `{"error":"forbidden"}`, http.StatusForbidden)
				return
			}
			ctx := WithIntegrationAuth(r.Context(), authCtx)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
