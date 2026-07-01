package apikeys

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const keyPrefixLen = 12

var ErrInvalidKey = errors.New("invalid api key")
var ErrForbidden = errors.New("forbidden")

type ConnectionProfile struct {
	Network string `json:"network,omitempty"` // docker | vpn | public
	Notes   string `json:"notes,omitempty"`
}

type Record struct {
	ID                uuid.UUID
	TenantID          *uuid.UUID
	Name              string
	KeyPrefix         string
	Scopes            []string
	ConnectionProfile ConnectionProfile
	ExpiresAt         *time.Time
	IsActive          bool
	RevokedAt         *time.Time
	LastUsedAt        *time.Time
	LastUsedIP        string
	CreatedByEmail    string
	CreatedAt         time.Time
}

type CreatedKey struct {
	Record Record
	Secret string
}

type Service struct {
	pool *pgxpool.Pool
}

func NewService(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool}
}

type CreateInput struct {
	TenantID          *uuid.UUID
	Name              string
	Scopes            []string
	ConnectionProfile ConnectionProfile
	ExpiresAt         *time.Time
	CreatedByEmail    string
}

func (s *Service) Create(ctx context.Context, in CreateInput) (CreatedKey, error) {
	scopes := ValidateScopes(in.Scopes)
	if len(scopes) == 0 {
		return CreatedKey{}, fmt.Errorf("at least one scope required")
	}
	if in.Name == "" {
		return CreatedKey{}, fmt.Errorf("name required")
	}
	for _, sc := range scopes {
		if sc == ScopeIntegrationBootstrap && in.TenantID != nil {
			return CreatedKey{}, fmt.Errorf("bootstrap scope requires platform key (no tenant)")
		}
		if sc != ScopeIntegrationBootstrap && in.TenantID == nil {
			return CreatedKey{}, fmt.Errorf("tenant required for scope %s", sc)
		}
	}

	prefix, err := randomPrefix()
	if err != nil {
		return CreatedKey{}, err
	}
	secretPart, err := randomSecret()
	if err != nil {
		return CreatedKey{}, err
	}
	fullSecret := fmt.Sprintf("erp_%s.%s", prefix, secretPart)
	hash, err := hashSecret(fullSecret)
	if err != nil {
		return CreatedKey{}, err
	}

	profileJSON, _ := json.Marshal(in.ConnectionProfile)
	id := uuid.New()
	_, err = s.pool.Exec(ctx, `
		INSERT INTO integration_api_keys(
			id, tenant_id, name, key_prefix, key_hash, scopes, connection_profile,
			expires_at, created_by_email
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
	`, id, in.TenantID, in.Name, prefix, string(hash), scopes, profileJSON, in.ExpiresAt, in.CreatedByEmail)
	if err != nil {
		return CreatedKey{}, err
	}

	rec := Record{
		ID:                id,
		TenantID:          in.TenantID,
		Name:              in.Name,
		KeyPrefix:         prefix,
		Scopes:            scopes,
		ConnectionProfile: in.ConnectionProfile,
		ExpiresAt:         in.ExpiresAt,
		IsActive:          true,
		CreatedByEmail:    in.CreatedByEmail,
		CreatedAt:         time.Now(),
	}
	return CreatedKey{Record: rec, Secret: fullSecret}, nil
}

func (s *Service) List(ctx context.Context, tenantID uuid.UUID) ([]Record, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, tenant_id, name, key_prefix, scopes, connection_profile,
		       expires_at, is_active, revoked_at, last_used_at, COALESCE(last_used_ip,''),
		       COALESCE(created_by_email,''), created_at
		FROM integration_api_keys
		WHERE tenant_id = $1
		ORDER BY created_at DESC
	`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanRecords(rows)
}

func (s *Service) Revoke(ctx context.Context, tenantID, keyID uuid.UUID) error {
	tag, err := s.pool.Exec(ctx, `
		UPDATE integration_api_keys
		SET is_active = false, revoked_at = NOW(), updated_at = NOW()
		WHERE id = $1 AND tenant_id = $2 AND revoked_at IS NULL
	`, keyID, tenantID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func (s *Service) Verify(ctx context.Context, presented string) (Record, error) {
	prefix, err := parsePresentedKey(presented)
	if err != nil {
		return Record{}, ErrInvalidKey
	}

	rows, err := s.pool.Query(ctx, `
		SELECT id, tenant_id, name, key_prefix, key_hash, scopes, connection_profile,
		       expires_at, is_active, revoked_at, last_used_at, COALESCE(last_used_ip,''),
		       COALESCE(created_by_email,''), created_at
		FROM integration_api_keys
		WHERE key_prefix = $1 AND is_active = true AND revoked_at IS NULL
	`, prefix)
	if err != nil {
		return Record{}, err
	}
	defer rows.Close()

	for rows.Next() {
		rec, hash, err := scanRecordWithHash(rows)
		if err != nil {
			return Record{}, err
		}
		if !checkSecret(presented, hash) {
			continue
		}
		if rec.ExpiresAt != nil && time.Now().After(*rec.ExpiresAt) {
			return Record{}, ErrInvalidKey
		}
		return rec, nil
	}
	return Record{}, ErrInvalidKey
}

func (s *Service) TouchLastUsed(ctx context.Context, keyID uuid.UUID, ip string) {
	_, _ = s.pool.Exec(ctx, `
		UPDATE integration_api_keys
		SET last_used_at = NOW(), last_used_ip = $2, updated_at = NOW()
		WHERE id = $1
	`, keyID, ip)
}

func ExtractFromRequest(r *http.Request) string {
	if v := strings.TrimSpace(r.Header.Get("X-API-Key")); v != "" {
		return v
	}
	auth := r.Header.Get("Authorization")
	if strings.HasPrefix(auth, "Bearer ") {
		token := strings.TrimSpace(strings.TrimPrefix(auth, "Bearer "))
		if strings.HasPrefix(token, "erp_") {
			return token
		}
	}
	return ""
}

func parsePresentedKey(presented string) (string, error) {
	if presented == "" || !strings.HasPrefix(presented, "erp_") {
		return "", ErrInvalidKey
	}
	parts := strings.SplitN(presented, ".", 2)
	if len(parts) != 2 || parts[1] == "" {
		return "", ErrInvalidKey
	}
	prefix := strings.TrimPrefix(parts[0], "erp_")
	if prefix == "" {
		return "", ErrInvalidKey
	}
	return prefix, nil
}

func randomPrefix() (string, error) {
	b := make([]byte, 9)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	s := base64.RawURLEncoding.EncodeToString(b)
	if len(s) > keyPrefixLen {
		s = s[:keyPrefixLen]
	}
	return strings.NewReplacer("-", "x", "_", "y").Replace(s), nil
}

func randomSecret() (string, error) {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func scanRecords(rows pgx.Rows) ([]Record, error) {
	var out []Record
	for rows.Next() {
		rec, _, err := scanRecordWithHash(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, rec)
	}
	return out, rows.Err()
}

func scanRecordWithHash(rows pgx.Rows) (Record, string, error) {
	var rec Record
	var tenantID *uuid.UUID
	var scopes []string
	var profileRaw []byte
	var hash string
	err := rows.Scan(
		&rec.ID, &tenantID, &rec.Name, &rec.KeyPrefix, &hash, &scopes, &profileRaw,
		&rec.ExpiresAt, &rec.IsActive, &rec.RevokedAt, &rec.LastUsedAt, &rec.LastUsedIP,
		&rec.CreatedByEmail, &rec.CreatedAt,
	)
	if err != nil {
		return Record{}, "", err
	}
	rec.TenantID = tenantID
	rec.Scopes = scopes
	if len(profileRaw) > 0 {
		_ = json.Unmarshal(profileRaw, &rec.ConnectionProfile)
	}
	return rec, hash, nil
}
