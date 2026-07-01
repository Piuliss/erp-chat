//go:build integration

package integration_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/Piuliss/erp-chat/internal/db"
	"github.com/Piuliss/erp-chat/internal/testutil"
)

func loginToken(t *testing.T, baseURL string) string {
	t.Helper()
	body, _ := json.Marshal(map[string]string{
		"email":     "dev@erpchat.local",
		"tenant_id": db.DemoTenantID,
	})
	resp, err := http.Post(baseURL+"/api/v1/auth/login", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		t.Fatalf("login status %d: %s", resp.StatusCode, b)
	}
	var out struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	if out.AccessToken == "" {
		t.Fatal("empty access_token")
	}
	return out.AccessToken
}

func authReq(t *testing.T, method, url, token string, payload any) *http.Response {
	t.Helper()
	var body io.Reader
	if payload != nil {
		b, _ := json.Marshal(payload)
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, url, body)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func TestHealth(t *testing.T) {
	pool := testutil.MustPool(t)
	srv := testutil.NewTestServer(t, pool)
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/api/v1/health")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("health status %d", resp.StatusCode)
	}
}

func TestLoginAndSetupStatus(t *testing.T) {
	pool := testutil.MustPool(t)
	srv := testutil.NewTestServer(t, pool)
	defer srv.Close()

	token := loginToken(t, srv.URL)
	resp := authReq(t, http.MethodGet, srv.URL+"/api/v1/setup/status", token, nil)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		t.Fatalf("setup status %d: %s", resp.StatusCode, b)
	}
}

func TestLumiBootstrap(t *testing.T) {
	pool := testutil.MustPool(t)
	srv := testutil.NewTestServer(t, pool)
	defer srv.Close()

	slug := fmt.Sprintf("it-%d", time.Now().UnixNano())
	body, _ := json.Marshal(map[string]string{"name": "Lumi Test", "slug": slug})
	req, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/v1/integrations/lumi/bootstrap", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Lumi-Service-Key", "lumi-dev-key")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		b, _ := io.ReadAll(resp.Body)
		t.Fatalf("bootstrap status %d: %s", resp.StatusCode, b)
	}
}

func TestGoldenQuestions(t *testing.T) {
	pool := testutil.MustPool(t)
	srv := testutil.NewTestServer(t, pool)
	defer srv.Close()

	token := loginToken(t, srv.URL)
	resp := authReq(t, http.MethodGet, srv.URL+"/api/v1/setup/golden-test/questions?connector=lumi", token, nil)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		t.Fatalf("golden questions %d: %s", resp.StatusCode, b)
	}
	var qs []map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&qs); err != nil {
		t.Fatal(err)
	}
	if len(qs) < 1 {
		t.Fatal("expected golden questions")
	}
}

func TestChatSessionMessage(t *testing.T) {
	pool := testutil.MustPool(t)
	srv := testutil.NewTestServer(t, pool)
	defer srv.Close()

	token := loginToken(t, srv.URL)
	sessResp := authReq(t, http.MethodPost, srv.URL+"/api/v1/chat/sessions", token, map[string]any{})
	defer sessResp.Body.Close()
	if sessResp.StatusCode != http.StatusOK && sessResp.StatusCode != http.StatusCreated {
		b, _ := io.ReadAll(sessResp.Body)
		t.Fatalf("create session %d: %s", sessResp.StatusCode, b)
	}
	var sess struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(sessResp.Body).Decode(&sess); err != nil {
		t.Fatal(err)
	}
	msgResp := authReq(t, http.MethodPost, srv.URL+"/api/v1/chat/sessions/"+sess.ID+"/messages", token, map[string]string{
		"content": "hola",
	})
	defer msgResp.Body.Close()
	if msgResp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(msgResp.Body)
		t.Fatalf("chat message %d: %s", msgResp.StatusCode, b)
	}
	var msg map[string]any
	if err := json.NewDecoder(msgResp.Body).Decode(&msg); err != nil {
		t.Fatal(err)
	}
	route, _ := msg["route"].(string)
	if route != "clarify" && route != "sql" && route != "kpi" && route != "rag" && route != "hybrid" {
		t.Fatalf("unexpected route %q", route)
	}
}

func TestDocumentCreate(t *testing.T) {
	pool := testutil.MustPool(t)
	srv := testutil.NewTestServer(t, pool)
	defer srv.Close()

	token := loginToken(t, srv.URL)
	resp := authReq(t, http.MethodPost, srv.URL+"/api/v1/documents", token, map[string]any{
		"title":   "Política test",
		"content": "Contenido de prueba para RAG.",
		"tags":    []string{},
	})
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		b, _ := io.ReadAll(resp.Body)
		body := string(b)
		if strings.Contains(body, "ollama") || strings.Contains(body, "embed") {
			t.Skipf("document embed unavailable: %s", body)
		}
		t.Fatalf("create document %d: %s", resp.StatusCode, b)
	}
}

func TestWidgetLoader(t *testing.T) {
	pool := testutil.MustPool(t)
	srv := testutil.NewTestServer(t, pool)
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/widget/v1/loader.js")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("loader.js status %d", resp.StatusCode)
	}
}
