package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestIssueTokenAndMiddlewareDevBypass(t *testing.T) {
	secret := "test-jwt-secret"
	issuer := "erp-chat-test"
	token, err := IssueToken(secret, issuer, Claims{
		TenantID: "11111111-1111-1111-1111-111111111111",
		Email:    "test@example.com",
		Role:     "tenant_admin",
	})
	if err != nil {
		t.Fatal(err)
	}
	if token == "" {
		t.Fatal("expected token")
	}

	var captured *Claims
	h := Middleware(secret, issuer, true)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := ClaimsFromContext(r.Context())
		if err != nil {
			t.Error(err)
			return
		}
		captured = c
	}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-Dev-Tenant-ID", "22222222-2222-2222-2222-222222222222")
	req.Header.Set("X-Dev-Role", "analyst")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	if captured == nil || captured.TenantID != "22222222-2222-2222-2222-222222222222" {
		t.Fatalf("unexpected claims %+v", captured)
	}
}

func TestMiddlewareRejectsMissingAuth(t *testing.T) {
	h := Middleware("secret", "issuer", false)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 got %d", rec.Code)
	}
}

func TestClaimsFromContextMissing(t *testing.T) {
	_, err := ClaimsFromContext(httptest.NewRequest(http.MethodGet, "/", nil).Context())
	if err == nil {
		t.Fatal("expected error without claims")
	}
}
