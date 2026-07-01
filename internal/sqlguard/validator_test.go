package sqlguard

import "testing"

func TestValidateReadOnlyAcceptsSelect(t *testing.T) {
	r := ValidateReadOnly("SELECT id FROM tenants", nil, 100)
	if !r.Valid {
		t.Fatalf("expected valid SELECT, reason=%s", r.Reason)
	}
	if r.SQL == "" {
		t.Fatal("expected normalized sql")
	}
}

func TestValidateReadOnlyAcceptsWith(t *testing.T) {
	r := ValidateReadOnly("WITH cte AS (SELECT 1) SELECT * FROM cte", nil, 0)
	if !r.Valid {
		t.Fatalf("expected valid WITH, reason=%s", r.Reason)
	}
}

func TestValidateReadOnlyRejectsInsert(t *testing.T) {
	r := ValidateReadOnly("INSERT INTO tenants VALUES (1)", nil, 100)
	if r.Valid {
		t.Fatal("expected INSERT to be rejected")
	}
}

func TestValidateReadOnlyRejectsMultipleStatements(t *testing.T) {
	r := ValidateReadOnly("SELECT 1; SELECT 2", nil, 100)
	if r.Valid {
		t.Fatal("expected multiple statements to be rejected")
	}
}

func TestValidateReadOnlyAddsLimit(t *testing.T) {
	r := ValidateReadOnly("SELECT * FROM tenants", nil, 50)
	if !r.Valid {
		t.Fatal(r.Reason)
	}
	if r.SQL[len(r.SQL)-8:] != "LIMIT 50" {
		t.Fatalf("expected LIMIT appended, got %q", r.SQL)
	}
}

func TestValidateReadOnlyEmpty(t *testing.T) {
	r := ValidateReadOnly("  ", nil, 100)
	if r.Valid {
		t.Fatal("empty sql should be invalid")
	}
}

func TestValidateReadOnlyRejectsForUpdate(t *testing.T) {
	r := ValidateReadOnly("SELECT * FROM tenants FOR UPDATE", nil, 100)
	if r.Valid {
		t.Fatal("FOR UPDATE should be rejected")
	}
}

func TestValidateReadOnlyRejectsSelectInto(t *testing.T) {
	r := ValidateReadOnly("SELECT id INTO temp FROM tenants", nil, 100)
	if r.Valid {
		t.Fatal("SELECT INTO should be rejected")
	}
}

func TestValidateReadOnlyRejectsVolatileFunc(t *testing.T) {
	r := ValidateReadOnly("SELECT pg_sleep(1)", nil, 100)
	if r.Valid {
		t.Fatal("pg_sleep should be rejected")
	}
}
