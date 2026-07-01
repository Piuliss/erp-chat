package setup

import (
	"context"
	"testing"

	"github.com/google/uuid"
)

func ptrFloat(f float64) *float64 { return &f }

func TestValidateGatesOK(t *testing.T) {
	score := 85.0
	st := OnboardingState{
		Steps: map[string]StepState{
			"catalog_review": {ApprovedCount: 12, MinRequired: 10},
			"kpis":           {Done: true},
			"golden_test":    {ScorePct: &score, MinRequired: 70},
		},
	}
	svc := &Service{}
	if err := svc.ValidateGates(context.Background(), uuid.New(), st); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

func TestValidateGatesCatalogInsufficient(t *testing.T) {
	st := OnboardingState{
		Steps: map[string]StepState{
			"catalog_review": {ApprovedCount: 3, MinRequired: 10},
			"kpis":           {Done: true},
			"golden_test":    {ScorePct: ptrFloat(80), MinRequired: 70},
		},
	}
	svc := &Service{}
	err := svc.ValidateGates(context.Background(), uuid.New(), st)
	ge, ok := err.(GateError)
	if !ok || ge.Step != "catalog_review" {
		t.Fatalf("expected catalog_review GateError, got %v", err)
	}
}

func TestValidateGatesKPIsMissing(t *testing.T) {
	st := OnboardingState{
		Steps: map[string]StepState{
			"catalog_review": {ApprovedCount: 15},
			"kpis":           {Done: false},
			"golden_test":    {ScorePct: ptrFloat(90)},
		},
	}
	svc := &Service{}
	err := svc.ValidateGates(context.Background(), uuid.New(), st)
	ge, ok := err.(GateError)
	if !ok || ge.Step != "kpis" {
		t.Fatalf("expected kpis GateError, got %v", err)
	}
}

func TestValidateGatesGoldenLowScore(t *testing.T) {
	st := OnboardingState{
		Steps: map[string]StepState{
			"catalog_review": {ApprovedCount: 15},
			"kpis":           {Done: true},
			"golden_test":    {ScorePct: ptrFloat(50), MinRequired: 70},
		},
	}
	svc := &Service{}
	err := svc.ValidateGates(context.Background(), uuid.New(), st)
	ge, ok := err.(GateError)
	if !ok || ge.Step != "golden_test" {
		t.Fatalf("expected golden_test GateError, got %v", err)
	}
}
