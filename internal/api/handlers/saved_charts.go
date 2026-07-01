package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/Piuliss/erp-chat/internal/savedcharts"
)

func (d *Deps) ListSavedCharts(w http.ResponseWriter, r *http.Request) {
	tid, err := d.resolveTenantID(r)
	if err != nil {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	if d.SavedCharts == nil {
		writeJSON(w, http.StatusOK, []savedcharts.Chart{})
		return
	}
	list, err := d.SavedCharts.List(r.Context(), tid)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (d *Deps) CreateSavedChart(w http.ResponseWriter, r *http.Request) {
	tid, err := d.resolveTenantID(r)
	if err != nil {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	var in struct {
		Title        string          `json:"title"`
		SQLText      string          `json:"sql_text"`
		VizType      string          `json:"viz_type"`
		VizSpec      json.RawMessage `json:"viz_spec"`
		SnapshotData json.RawMessage `json:"snapshot_data"`
		IsPublic     bool            `json:"is_public"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, `{"error":"invalid body"}`, http.StatusBadRequest)
		return
	}
	if in.Title == "" {
		http.Error(w, `{"error":"title required"}`, http.StatusBadRequest)
		return
	}
	email := ""
	if claims, err := authClaims(r); err == nil {
		email = claims.Email
	}
	id, err := d.SavedCharts.Create(r.Context(), tid, savedcharts.CreateInput{
		Title:          in.Title,
		SQLText:        in.SQLText,
		VizType:        in.VizType,
		VizSpec:        in.VizSpec,
		SnapshotData:   in.SnapshotData,
		CreatedByEmail: email,
		IsPublic:       in.IsPublic,
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]uuid.UUID{"id": id})
}

func (d *Deps) GetSavedChart(w http.ResponseWriter, r *http.Request) {
	tid, err := d.resolveTenantID(r)
	if err != nil {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, `{"error":"invalid id"}`, http.StatusBadRequest)
		return
	}
	c, err := d.SavedCharts.Get(r.Context(), tid, id)
	if err != nil {
		http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
		return
	}
	writeJSON(w, http.StatusOK, c)
}

func (d *Deps) DeleteSavedChart(w http.ResponseWriter, r *http.Request) {
	tid, err := d.resolveTenantID(r)
	if err != nil {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, `{"error":"invalid id"}`, http.StatusBadRequest)
		return
	}
	if err := d.SavedCharts.Delete(r.Context(), tid, id); err != nil {
		http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (d *Deps) SavedChartEmbed(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, `{"error":"invalid id"}`, http.StatusBadRequest)
		return
	}
	var c savedcharts.Chart
	if tid, err := d.resolveTenantID(r); err == nil {
		c, err = d.SavedCharts.Get(r.Context(), tid, id)
		if err != nil {
			http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
			return
		}
	} else {
		c, err = d.SavedCharts.GetPublic(r.Context(), id)
		if err != nil {
			http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
			return
		}
	}
	writeJSON(w, http.StatusOK, d.SavedCharts.EmbedConfig(c))
}
