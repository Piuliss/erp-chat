package widget

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Service struct {
	pool   *pgxpool.Pool
	secret string
}

func NewService(pool *pgxpool.Pool, secret string) *Service {
	return &Service{pool: pool, secret: secret}
}

type BootstrapRequest struct {
	WidgetID string `json:"widget_id"`
	Origin   string `json:"origin"`
}

type PublicConfig struct {
	WidgetID          string                 `json:"widget_id"`
	Name              string                 `json:"name"`
	Theme             map[string]interface{} `json:"theme"`
	ContextExtractors map[string]interface{} `json:"context_extractors"`
	AppURL            string                 `json:"app_url"`
	Version           string                 `json:"version"`
}

func (s *Service) GetPublicConfig(ctx context.Context, widgetID, appURL string) (PublicConfig, error) {
	var name string
	var theme, extractors []byte
	var active bool
	err := s.pool.QueryRow(ctx, `
		SELECT name, theme, context_extractors, is_active FROM widgets WHERE public_key = $1
	`, widgetID).Scan(&name, &theme, &extractors, &active)
	if err != nil || !active {
		return PublicConfig{}, fmt.Errorf("widget not found")
	}
	cfg := PublicConfig{WidgetID: widgetID, Name: name, AppURL: appURL, Version: "v1"}
	_ = json.Unmarshal(theme, &cfg.Theme)
	_ = json.Unmarshal(extractors, &cfg.ContextExtractors)
	if cfg.Theme == nil {
		cfg.Theme = map[string]interface{}{"primary": "#2563eb"}
	}
	return cfg, nil
}

func (s *Service) Bootstrap(ctx context.Context, widgetID, origin string) (string, uuid.UUID, error) {
	var tenantID uuid.UUID
	var active bool
	err := s.pool.QueryRow(ctx, `
		SELECT w.tenant_id, w.is_active FROM widgets w
		WHERE w.public_key = $1
	`, widgetID).Scan(&tenantID, &active)
	if err != nil || !active {
		return "", uuid.Nil, fmt.Errorf("widget not found")
	}
	var allowed bool
	rows, err := s.pool.Query(ctx, `SELECT origin_pattern FROM widget_origins WHERE widget_id = (SELECT id FROM widgets WHERE public_key=$1)`, widgetID)
	if err != nil {
		return "", uuid.Nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var pattern string
		if err := rows.Scan(&pattern); err != nil {
			return "", uuid.Nil, err
		}
		if matchOrigin(origin, pattern) {
			allowed = true
			break
		}
	}
	if !allowed {
		return "", uuid.Nil, fmt.Errorf("origin not allowed")
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"widget_id":  widgetID,
		"tenant_id":  tenantID.String(),
		"exp":        time.Now().Add(15 * time.Minute).Unix(),
		"typ":        "widget_session",
	})
	signed, err := token.SignedString([]byte(s.secret))
	return signed, tenantID, err
}

func matchOrigin(origin, pattern string) bool {
	if pattern == "*" {
		return true
	}
	return strings.HasPrefix(origin, pattern) || origin == pattern
}

func VerifyWidgetToken(secret, tokenStr string) (tenantID, widgetID string, err error) {
	token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
		return []byte(secret), nil
	})
	if err != nil || !token.Valid {
		return "", "", fmt.Errorf("invalid widget token")
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return "", "", fmt.Errorf("invalid claims")
	}
	return fmt.Sprint(claims["tenant_id"]), fmt.Sprint(claims["widget_id"]), nil
}

func SignWebhook(payload []byte, key string) string {
	m := hmac.New(sha256.New, []byte(key))
	m.Write(payload)
	return hex.EncodeToString(m.Sum(nil))
}
