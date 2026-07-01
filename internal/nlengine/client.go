package nlengine

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type Client struct {
	baseURL string
	key     string
	http    *http.Client
}

func New(baseURL, serviceKey string) *Client {
	baseURL = strings.TrimSpace(baseURL)
	if baseURL == "" {
		return nil
	}
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		key:     serviceKey,
		http:    &http.Client{Timeout: 120 * time.Second},
	}
}

func (c *Client) Enabled() bool {
	return c != nil && c.baseURL != ""
}

type Connection struct {
	Type            string   `json:"type"`
	Host            string   `json:"host"`
	Port            int      `json:"port"`
	DatabaseName    string   `json:"database_name"`
	Username        string   `json:"username"`
	Password        string   `json:"password"`
	SSLMode         string   `json:"ssl_mode"`
	SchemaAllowlist []string `json:"schema_allowlist"`
}

type HistoryMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type AskRequest struct {
	TenantID            string          `json:"tenant_id"`
	Question            string          `json:"question"`
	Module              string          `json:"module,omitempty"`
	SchemaContext       string          `json:"schema_context,omitempty"`
	ERPContext          json.RawMessage `json:"erp_context,omitempty"`
	Connection          *Connection     `json:"connection,omitempty"`
	ConversationHistory []HistoryMessage `json:"conversation_history,omitempty"`
}

type askResponse struct {
	Route      string  `json:"route"`
	AnswerText string  `json:"answer_text"`
	Confidence float64 `json:"confidence"`
	SQL        *struct {
		Generated      string `json:"generated"`
		Validated      bool   `json:"validated"`
		ExplainSummary string `json:"explain_summary,omitempty"`
	} `json:"sql,omitempty"`
	Data *struct {
		Columns  []string        `json:"columns"`
		Rows     [][]interface{} `json:"rows"`
		RowCount int             `json:"row_count"`
	} `json:"data,omitempty"`
	Visualization *struct {
		Type string `json:"type"`
	} `json:"visualization,omitempty"`
	Engine      string  `json:"engine,omitempty"`
	SQLRetries  int     `json:"sql_retries,omitempty"`
}

type ContextPayload struct {
	TenantID string                   `json:"tenant_id"`
	Entities []map[string]interface{} `json:"entities"`
	Glossary []map[string]interface{} `json:"glossary,omitempty"`
}

func (c *Client) Ask(ctx context.Context, req AskRequest) (askResponse, error) {
	var out askResponse
	if err := c.post(ctx, "/internal/v1/ask", req, &out); err != nil {
		return out, err
	}
	return out, nil
}

func (c *Client) SyncContext(ctx context.Context, payload ContextPayload) error {
	return c.post(ctx, "/internal/v1/context", payload, nil)
}

func (c *Client) Health(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/health", nil)
	if err != nil {
		return err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("nl-engine health %d: %s", resp.StatusCode, string(b))
	}
	return nil
}

func (c *Client) post(ctx context.Context, path string, body any, out any) error {
	b, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-NL-Engine-Key", c.key)
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return fmt.Errorf("nl-engine %s: %s", path, string(raw))
	}
	if out != nil && len(raw) > 0 {
		if err := json.Unmarshal(raw, out); err != nil {
			return err
		}
	}
	return nil
}
