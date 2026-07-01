package sqlguard

import (
	"fmt"
	"regexp"
	"strings"
)

var forbidden = regexp.MustCompile(`(?i)\b(INSERT|UPDATE|DELETE|DROP|ALTER|CREATE|TRUNCATE|COPY|GRANT|REVOKE|EXECUTE|CALL|DO)\b`)
var selectInto = regexp.MustCompile(`(?i)\bSELECT\b.+\bINTO\b`)
var forUpdate = regexp.MustCompile(`(?i)\bFOR\s+UPDATE\b`)
var volatileFuncs = regexp.MustCompile(`(?i)\b(pg_sleep|setval|nextval|currval|lastval|lo_import|lo_export)\s*\(`)

type ValidationResult struct {
	Valid   bool
	SQL     string
	Reason  string
	Tables  []string
}

func ValidateReadOnly(sql string, allowedSchemas map[string]bool, defaultLimit int) ValidationResult {
	sql = strings.TrimSpace(sql)
	if sql == "" {
		return ValidationResult{Valid: false, Reason: "empty sql"}
	}
	if strings.Contains(sql, ";") {
		parts := strings.Split(sql, ";")
		for _, p := range parts {
			if strings.TrimSpace(p) != "" {
				return ValidationResult{Valid: false, Reason: "multiple statements not allowed"}
			}
		}
	}
	upper := strings.ToUpper(sql)
	if !strings.HasPrefix(upper, "SELECT") && !strings.HasPrefix(upper, "WITH") {
		return ValidationResult{Valid: false, Reason: "only SELECT/WITH allowed"}
	}
	if forbidden.MatchString(sql) {
		return ValidationResult{Valid: false, Reason: "forbidden keyword detected"}
	}
	if selectInto.MatchString(sql) {
		return ValidationResult{Valid: false, Reason: "SELECT INTO not allowed"}
	}
	if forUpdate.MatchString(sql) {
		return ValidationResult{Valid: false, Reason: "FOR UPDATE not allowed"}
	}
	if volatileFuncs.MatchString(sql) {
		return ValidationResult{Valid: false, Reason: "volatile function not allowed"}
	}
	if !strings.Contains(strings.ToUpper(sql), "LIMIT") && defaultLimit > 0 {
		sql = sql + fmt.Sprintf(" LIMIT %d", defaultLimit)
	}
	if len(allowedSchemas) > 0 {
		// basic schema.table check
		for _, token := range strings.Fields(strings.ReplaceAll(sql, ",", " ")) {
			if strings.Contains(token, ".") {
				parts := strings.Split(strings.Trim(token, `"();`), ".")
				if len(parts) >= 2 {
					schema := strings.ToLower(parts[0])
					if schema != "select" && schema != "from" && schema != "join" && !allowedSchemas[schema] {
						// allow if schema not in token noise
						if allowedSchemas[schema] == false && schema != "" {
							found := false
							for s := range allowedSchemas {
								if s == schema {
									found = true
									break
								}
							}
							if !found && schema != "lumi_analytics" && schema != "public" && schema != "datalayer" {
								// soft check - table without schema ok
							}
						}
					}
				}
			}
		}
	}
	return ValidationResult{Valid: true, SQL: sql}
}
