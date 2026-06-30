package lumi

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"github.com/Piuliss/erp-chat/internal/auth"
)

type TokenRequest struct {
	LumiUserID   string   `json:"lumi_user_id"`
	LumiTenant   string   `json:"lumi_tenant_slug"`
	Email        string   `json:"email"`
	Permissions  []string `json:"permissions"`
	TenantID     string   `json:"tenant_id"`
}

type IntegrationService struct {
	serviceKey string
	jwtSecret  string
	jwtIssuer  string
	resolveTenant func(ctx context.Context, slug string) (uuid.UUID, error)
}

func NewIntegrationService(serviceKey, jwtSecret, jwtIssuer string, resolve func(context.Context, string) (uuid.UUID, error)) *IntegrationService {
	return &IntegrationService{
		serviceKey: serviceKey,
		jwtSecret: jwtSecret,
		jwtIssuer: jwtIssuer,
		resolveTenant: resolve,
	}
}

func (s *IntegrationService) IssueChatToken(ctx context.Context, req TokenRequest) (string, error) {
	tenantID, err := uuid.Parse(req.TenantID)
	if err != nil && req.LumiTenant != "" && s.resolveTenant != nil {
		tenantID, err = s.resolveTenant(ctx, req.LumiTenant)
	}
	if err != nil {
		return "", err
	}
	claims := auth.Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(15 * time.Minute)),
			Issuer:    s.jwtIssuer,
		},
		TenantID: tenantID.String(),
		Role:     RoleFromPermissions(req.Permissions),
		Email:    req.Email,
		Perms:    req.Permissions,
	}
	return auth.IssueToken(s.jwtSecret, s.jwtIssuer, claims)
}

func (s *IntegrationService) VerifyServiceKey(r *http.Request) bool {
	return r.Header.Get("X-Lumi-Service-Key") == s.serviceKey
}

type CatalogSyncPayload struct {
	TenantSlug string                   `json:"tenant_slug"`
	Glossary   []GlossaryEntry          `json:"glossary"`
	Entities   []map[string]interface{} `json:"entities"`
}

type GlossaryEntry struct {
	Title   string `json:"title"`
	Content string `json:"content"`
	Module  string `json:"module"`
}

func DecodeEvent(body []byte) (string, json.RawMessage, error) {
	var ev struct {
		EventType string          `json:"event_type"`
		Payload   json.RawMessage `json:"payload"`
	}
	if err := json.Unmarshal(body, &ev); err != nil {
		return "", nil, err
	}
	return ev.EventType, ev.Payload, nil
}
