//go:build integration

package integration_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/Piuliss/erp-chat/internal/apikeys"
	"github.com/Piuliss/erp-chat/internal/db"
	"github.com/Piuliss/erp-chat/internal/testutil"
)

func TestAPIKeyLifecycle(t *testing.T) {
	pool := testutil.MustPool(t)
	svc := apikeys.NewService(pool)
	tid := uuid.MustParse(db.DemoTenantID)

	created, err := svc.Create(context.Background(), apikeys.CreateInput{
		TenantID: &tid,
		Name:     "integration-test",
		Scopes:   []string{apikeys.ScopeIntegrationEvents},
		ConnectionProfile: apikeys.ConnectionProfile{Network: "docker"},
	})
	if err != nil {
		t.Fatal(err)
	}

	_, err = svc.Verify(context.Background(), created.Secret)
	if err != nil {
		t.Fatal(err)
	}

	if err := svc.Revoke(context.Background(), tid, created.Record.ID); err != nil {
		t.Fatal(err)
	}
}
