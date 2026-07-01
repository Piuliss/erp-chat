package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/Piuliss/erp-chat/internal/apikeys"
	"github.com/Piuliss/erp-chat/internal/auth"
)

func (d *Deps) IntegrationMiddleware() func(http.Handler) http.Handler {
	return auth.IntegrationMiddleware(
		func(r *http.Request) (auth.IntegrationAuth, error) {
			raw := apikeys.ExtractFromRequest(r)
			if raw == "" {
				return auth.IntegrationAuth{}, apikeys.ErrInvalidKey
			}
			rec, err := d.APIKeys.Verify(r.Context(), raw)
			if err != nil {
				return auth.IntegrationAuth{}, err
			}
			d.APIKeys.TouchLastUsed(r.Context(), rec.ID, r.RemoteAddr)
			return auth.IntegrationAuth{
				KeyID:    rec.ID,
				TenantID: rec.TenantID,
				Scopes:   rec.Scopes,
				Platform: rec.TenantID == nil,
			}, nil
		},
		func(r *http.Request) bool {
			return d.Lumi.VerifyServiceKey(r)
		},
	)
}

func (d *Deps) requireIntegrationScope(w http.ResponseWriter, r *http.Request, scope string) bool {
	if !auth.HasIntegrationScope(r.Context(), scope) {
		http.Error(w, `{"error":"forbidden"}`, http.StatusForbidden)
		return false
	}
	return true
}

func (d *Deps) resolveIntegrationTenantSlug(w http.ResponseWriter, r *http.Request, slug string) (uuid.UUID, bool) {
	if slug == "" {
		http.Error(w, `{"error":"tenant_slug required"}`, http.StatusBadRequest)
		return uuid.Nil, false
	}
	integ, ok := auth.IntegrationAuthFromContext(r.Context())
	if ok && integ.Platform {
		id, err := d.Tenants.GetBySlug(r.Context(), slug)
		if err != nil {
			http.Error(w, `{"error":"tenant not found"}`, http.StatusBadRequest)
			return uuid.Nil, false
		}
		return id, true
	}
	tid, ok := auth.IntegrationTenantID(r.Context())
	if !ok {
		http.Error(w, `{"error":"forbidden"}`, http.StatusForbidden)
		return uuid.Nil, false
	}
	resolved, err := d.Tenants.GetBySlug(r.Context(), slug)
	if err != nil || resolved != tid {
		http.Error(w, `{"error":"tenant mismatch"}`, http.StatusForbidden)
		return uuid.Nil, false
	}
	return tid, true
}

func (d *Deps) IntegrationListDataSources(w http.ResponseWriter, r *http.Request) {
	if !d.requireIntegrationScope(w, r, apikeys.ScopeDataSourceRead) {
		return
	}
	tid, ok := auth.IntegrationTenantID(r.Context())
	if !ok {
		http.Error(w, `{"error":"tenant-scoped key required"}`, http.StatusForbidden)
		return
	}
	list, err := d.Sources.List(r.Context(), tid)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (d *Deps) IntegrationCreateDataSource(w http.ResponseWriter, r *http.Request) {
	if !d.requireIntegrationScope(w, r, apikeys.ScopeDataSourceWrite) {
		return
	}
	tid, ok := auth.IntegrationTenantID(r.Context())
	if !ok {
		http.Error(w, `{"error":"tenant-scoped key required"}`, http.StatusForbidden)
		return
	}
	var in DataSourceInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, `{"error":"invalid body"}`, http.StatusBadRequest)
		return
	}
	if in.Type == "" {
		in.Type = "direct"
	}
	if in.ConnectorType == "" {
		in.ConnectorType = "generic_pg"
	}
	if in.Port == 0 {
		in.Port = 5432
	}
	if in.SSLMode == "" {
		in.SSLMode = "disable"
	}
	id, err := d.Sources.Create(r.Context(), tid, in)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]interface{}{
		"id":   id,
		"name": in.Name,
		"host": in.Host,
		"type": in.Type,
	})
}

func (d *Deps) IntegrationTestDataSource(w http.ResponseWriter, r *http.Request) {
	if !d.requireIntegrationScope(w, r, apikeys.ScopeDataSourceRead) {
		return
	}
	tid, ok := auth.IntegrationTenantID(r.Context())
	if !ok {
		http.Error(w, `{"error":"tenant-scoped key required"}`, http.StatusForbidden)
		return
	}
	dsID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, `{"error":"invalid id"}`, http.StatusBadRequest)
		return
	}
	if err := d.Sources.Test(r.Context(), tid, dsID); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]interface{}{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true})
}

func (d *Deps) IntegrationSyncCatalog(w http.ResponseWriter, r *http.Request) {
	if !d.requireIntegrationScope(w, r, apikeys.ScopeCatalogWrite) {
		return
	}
	tid, ok := auth.IntegrationTenantID(r.Context())
	if !ok {
		http.Error(w, `{"error":"tenant-scoped key required"}`, http.StatusForbidden)
		return
	}
	dsID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, `{"error":"invalid id"}`, http.StatusBadRequest)
		return
	}
	n, err := d.Catalog.SyncFromDataSource(r.Context(), tid, dsID, d.EncKey)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"synced": n})
}
