package datasource

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/Piuliss/erp-chat/internal/security"
)

type SourceConfig struct {
	Type            string
	Host            string
	Port            int
	DatabaseName    string
	Username        string
	PasswordStored  string
	SSLMode         string
	SchemaAllowlist []string
	ConnectorConfig json.RawMessage
	EncryptionKey   string
}

func (c SourceConfig) Password() (string, error) {
	return security.DecryptSecret(c.EncryptionKey, c.PasswordStored)
}

func OpenDriver(ctx context.Context, cfg SourceConfig) (Driver, error) {
	switch cfg.Type {
	case "", "direct", "pooled":
		pass, err := cfg.Password()
		if err != nil {
			return nil, err
		}
		cs := BuildConnString(cfg.Host, cfg.Port, cfg.DatabaseName, cfg.Username, pass, cfg.SSLMode)
		return NewDirectPGDriver(ctx, cs, joinSchemaList(cfg.SchemaAllowlist))
	case "supabase_rest":
		pass, err := cfg.Password()
		if err != nil {
			return nil, err
		}
		var meta struct {
			RESTURL string `json:"rest_url"`
		}
		_ = json.Unmarshal(cfg.ConnectorConfig, &meta)
		base := meta.RESTURL
		if base == "" {
			base = fmt.Sprintf("%s/rest/v1", trimSlash(cfg.Host))
		}
		return NewSupabaseRESTDriver(base, pass, cfg.ConnectorConfig), nil
	default:
		return nil, fmt.Errorf("unsupported data source type: %s", cfg.Type)
	}
}

func joinSchemaList(schemas []string) string {
	if len(schemas) == 0 {
		return ""
	}
	out := schemas[0]
	for _, s := range schemas[1:] {
		out += "," + s
	}
	return out
}

func trimSlash(s string) string {
	for len(s) > 0 && s[len(s)-1] == '/' {
		s = s[:len(s)-1]
	}
	return s
}
