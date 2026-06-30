package datasource

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// SupabaseRESTDriver reads exposed tables via PostgREST (phase 5 intermediated mode).
type SupabaseRESTDriver struct {
	BaseURL string
	APIKey  string
	Tables  []TableMeta
	client  *http.Client
}

func NewSupabaseRESTDriver(baseURL, apiKey string, connectorConfig json.RawMessage) *SupabaseRESTDriver {
	d := &SupabaseRESTDriver{
		BaseURL: strings.TrimRight(baseURL, "/"),
		APIKey:  apiKey,
		client:  &http.Client{Timeout: 15 * time.Second},
	}
	var cfg struct {
		ExposedTables []struct {
			Schema string `json:"schema"`
			Table  string `json:"table"`
		} `json:"exposed_tables"`
	}
	_ = json.Unmarshal(connectorConfig, &cfg)
	for _, t := range cfg.ExposedTables {
		d.Tables = append(d.Tables, TableMeta{Schema: t.Schema, Table: t.Table})
	}
	return d
}

func (s *SupabaseRESTDriver) TestConnection(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.BaseURL+"/", nil)
	if err != nil {
		return err
	}
	s.applyHeaders(req)
	resp, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("postgrest status %d: %s", resp.StatusCode, string(b))
	}
	return nil
}

func (s *SupabaseRESTDriver) ExecuteReadQuery(ctx context.Context, sql string) (QueryResult, error) {
	table, limit, err := parseSimpleSelect(sql)
	if err != nil {
		return QueryResult{}, fmt.Errorf("supabase REST mode supports simple SELECT * FROM schema.table only: %w", err)
	}
	url := fmt.Sprintf("%s/%s?select=*&limit=%d", s.BaseURL, table, limit)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return QueryResult{}, err
	}
	s.applyHeaders(req)
	resp, err := s.client.Do(req)
	if err != nil {
		return QueryResult{}, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return QueryResult{}, fmt.Errorf("postgrest %d: %s", resp.StatusCode, string(body))
	}
	var rows []map[string]interface{}
	if err := json.Unmarshal(body, &rows); err != nil {
		return QueryResult{}, err
	}
	if len(rows) == 0 {
		return QueryResult{Columns: []string{}, Rows: [][]interface{}{}, RowCount: 0}, nil
	}
	cols := make([]string, 0, len(rows[0]))
	for k := range rows[0] {
		cols = append(cols, k)
	}
	data := make([][]interface{}, 0, len(rows))
	for _, row := range rows {
		line := make([]interface{}, len(cols))
		for i, c := range cols {
			line[i] = row[c]
		}
		data = append(data, line)
	}
	return QueryResult{Columns: cols, Rows: data, RowCount: len(data)}, nil
}

func (s *SupabaseRESTDriver) ListTables(ctx context.Context, schemas []string) ([]TableMeta, error) {
	if len(s.Tables) > 0 {
		return s.Tables, nil
	}
	return nil, fmt.Errorf("configure exposed_tables in connector_config for supabase_rest")
}

func (s *SupabaseRESTDriver) applyHeaders(req *http.Request) {
	req.Header.Set("apikey", s.APIKey)
	req.Header.Set("Authorization", "Bearer "+s.APIKey)
	req.Header.Set("Accept", "application/json")
}

func parseSimpleSelect(sql string) (table string, limit int, err error) {
	limit = 1000
	lower := strings.ToLower(strings.TrimSpace(sql))
	if !strings.HasPrefix(lower, "select") {
		return "", 0, fmt.Errorf("not a SELECT")
	}
	fromIdx := strings.Index(lower, " from ")
	if fromIdx < 0 {
		return "", 0, fmt.Errorf("missing FROM")
	}
	rest := strings.TrimSpace(sql[fromIdx+6:])
	rest = strings.TrimSuffix(rest, ";")
	parts := strings.Fields(rest)
	if len(parts) == 0 {
		return "", 0, fmt.Errorf("missing table")
	}
	table = parts[0]
	for i := 0; i < len(parts)-1; i++ {
		if strings.EqualFold(parts[i], "limit") {
			fmt.Sscanf(parts[i+1], "%d", &limit)
		}
	}
	table = strings.ReplaceAll(table, "\"", "")
	return table, limit, nil
}

var _ Driver = (*SupabaseRESTDriver)(nil)
