package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/Piuliss/erp-chat/internal/apikeys"
	"github.com/Piuliss/erp-chat/internal/auth"
)

type integrationAPIKeyDTO struct {
	ID                uuid.UUID                `json:"id"`
	Name              string                   `json:"name"`
	KeyPrefix         string                   `json:"key_prefix"`
	Scopes            []string                 `json:"scopes"`
	ConnectionProfile apikeys.ConnectionProfile `json:"connection_profile"`
	ExpiresAt         *string                  `json:"expires_at,omitempty"`
	IsActive          bool                     `json:"is_active"`
	LastUsedAt        *string                  `json:"last_used_at,omitempty"`
	CreatedAt         string                   `json:"created_at"`
}

func toKeyDTO(rec apikeys.Record) integrationAPIKeyDTO {
	dto := integrationAPIKeyDTO{
		ID:                rec.ID,
		Name:              rec.Name,
		KeyPrefix:         rec.KeyPrefix,
		Scopes:            rec.Scopes,
		ConnectionProfile: rec.ConnectionProfile,
		IsActive:          rec.IsActive,
		CreatedAt:         rec.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
	if rec.ExpiresAt != nil {
		s := rec.ExpiresAt.Format("2006-01-02T15:04:05Z07:00")
		dto.ExpiresAt = &s
	}
	if rec.LastUsedAt != nil {
		s := rec.LastUsedAt.Format("2006-01-02T15:04:05Z07:00")
		dto.LastUsedAt = &s
	}
	return dto
}

func (d *Deps) ListIntegrationAPIKeys(w http.ResponseWriter, r *http.Request) {
	tid, err := d.resolveTenantID(r)
	if err != nil {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	list, err := d.APIKeys.List(r.Context(), tid)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	out := make([]integrationAPIKeyDTO, 0, len(list))
	for _, rec := range list {
		out = append(out, toKeyDTO(rec))
	}
	writeJSON(w, http.StatusOK, out)
}

func (d *Deps) CreateIntegrationAPIKey(w http.ResponseWriter, r *http.Request) {
	tid, err := d.resolveTenantID(r)
	if err != nil {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	var in struct {
		Name              string                    `json:"name"`
		Scopes            []string                  `json:"scopes"`
		ConnectionProfile apikeys.ConnectionProfile `json:"connection_profile"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, `{"error":"invalid body"}`, http.StatusBadRequest)
		return
	}
	email := ""
	if claims, err := authClaims(r); err == nil {
		email = claims.Email
	}
	tenantID := tid
	created, err := d.APIKeys.Create(r.Context(), apikeys.CreateInput{
		TenantID:          &tenantID,
		Name:              in.Name,
		Scopes:            in.Scopes,
		ConnectionProfile: in.ConnectionProfile,
		CreatedByEmail:    email,
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]interface{}{
		"api_key": toKeyDTO(created.Record),
		"secret":  created.Secret,
	})
}

func (d *Deps) RevokeIntegrationAPIKey(w http.ResponseWriter, r *http.Request) {
	tid, err := d.resolveTenantID(r)
	if err != nil {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	keyID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, `{"error":"invalid id"}`, http.StatusBadRequest)
		return
	}
	if err := d.APIKeys.Revoke(r.Context(), tid, keyID); err != nil {
		http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "revoked"})
}

func authClaims(r *http.Request) (*auth.Claims, error) {
	return auth.ClaimsFromContext(r.Context())
}
