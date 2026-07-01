package handlers

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

func (d *Deps) UploadDocumentCSV(w http.ResponseWriter, r *http.Request) {
	tid, err := d.resolveTenantID(r)
	if err != nil {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		http.Error(w, `{"error":"invalid multipart"}`, http.StatusBadRequest)
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, `{"error":"file required"}`, http.StatusBadRequest)
		return
	}
	defer file.Close()
	title := r.FormValue("title")
	if title == "" {
		title = header.Filename
	}
	content, rowCount, err := csvToText(file)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, err.Error()), http.StatusBadRequest)
		return
	}
	docID, err := d.RAG.CreateDocument(r.Context(), tid, title, "csv://"+header.Filename, "text/csv", []string{"csv"})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if err := d.RAG.IndexDocument(r.Context(), tid, docID, title, content); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]interface{}{"id": docID, "rows": rowCount})
}

func csvToText(r io.Reader) (string, int, error) {
	reader := csv.NewReader(r)
	reader.LazyQuotes = true
	records, err := reader.ReadAll()
	if err != nil {
		return "", 0, err
	}
	if len(records) == 0 {
		return "", 0, fmt.Errorf("empty csv")
	}
	header := records[0]
	var b strings.Builder
	for i, row := range records[1:] {
		b.WriteString(fmt.Sprintf("Row %d:\n", i+1))
		for j, cell := range row {
			col := "col"
			if j < len(header) {
				col = header[j]
			}
			b.WriteString(fmt.Sprintf("  %s: %s\n", col, cell))
		}
		b.WriteString("\n")
	}
	return b.String(), len(records) - 1, nil
}

func (d *Deps) ReindexAllDocuments(w http.ResponseWriter, r *http.Request) {
	tid, err := d.resolveTenantID(r)
	if err != nil {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	if d.Jobs == nil {
		http.Error(w, `{"error":"jobs unavailable"}`, http.StatusServiceUnavailable)
		return
	}
	if err := d.Jobs.Enqueue(r.Context(), tid, "documents.reindex_all", map[string]string{"tenant_id": tid.String()}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]string{"status": "queued"})
}

func (d *Deps) UpdateDataSource(w http.ResponseWriter, r *http.Request) {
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
	var in DataSourceInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, `{"error":"invalid body"}`, http.StatusBadRequest)
		return
	}
	if err := d.Sources.Update(r.Context(), tid, id, in); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "updated"})
}
