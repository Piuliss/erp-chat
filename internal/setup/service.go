package setup

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type OnboardingState struct {
	SetupComplete bool                   `json:"setup_complete"`
	CurrentStep   string                 `json:"current_step"`
	Steps         map[string]StepState   `json:"steps"`
}

type StepState struct {
	Done         bool        `json:"done"`
	DataSourceID *uuid.UUID  `json:"data_source_id,omitempty"`
	ConnectorType string     `json:"connector_type,omitempty"`
	ApprovedCount int        `json:"approved_count,omitempty"`
	MinRequired   int        `json:"min_required,omitempty"`
	ScorePct      *float64   `json:"score_pct,omitempty"`
}

type Service struct {
	pool *pgxpool.Pool
}

func NewService(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool}
}

func defaultState() OnboardingState {
	return OnboardingState{
		SetupComplete: false,
		CurrentStep:   "welcome",
		Steps: map[string]StepState{
			"connect":        {MinRequired: 1},
			"connector":      {},
			"discovery":      {},
			"catalog_review": {MinRequired: 10},
			"kpis":           {MinRequired: 1},
			"golden_test":    {MinRequired: 70},
		},
	}
}

func (s *Service) GetStatus(ctx context.Context, tenantID uuid.UUID) (OnboardingState, error) {
	var settings []byte
	err := s.pool.QueryRow(ctx, `SELECT settings FROM tenants WHERE id=$1`, tenantID).Scan(&settings)
	if err != nil {
		return OnboardingState{}, err
	}
	var root map[string]json.RawMessage
	if err := json.Unmarshal(settings, &root); err != nil || root["onboarding"] == nil {
		st := defaultState()
		return st, nil
	}
	var st OnboardingState
	if err := json.Unmarshal(root["onboarding"], &st); err != nil {
		st = defaultState()
	}
	if st.Steps == nil {
		st.Steps = defaultState().Steps
	}
	return st, nil
}

func (s *Service) PatchStatus(ctx context.Context, tenantID uuid.UUID, currentStep string, steps map[string]StepState) error {
	st, err := s.GetStatus(ctx, tenantID)
	if err != nil {
		return err
	}
	if currentStep != "" {
		st.CurrentStep = currentStep
	}
	if steps != nil {
		if st.Steps == nil {
			st.Steps = defaultState().Steps
		}
		for key, patch := range steps {
			cur := st.Steps[key]
			if patch.Done {
				cur.Done = true
			}
			if patch.DataSourceID != nil {
				cur.DataSourceID = patch.DataSourceID
			}
			if patch.ConnectorType != "" {
				cur.ConnectorType = patch.ConnectorType
			}
			if patch.ApprovedCount > 0 {
				cur.ApprovedCount = patch.ApprovedCount
			}
			if patch.MinRequired > 0 {
				cur.MinRequired = patch.MinRequired
			}
			if patch.ScorePct != nil {
				cur.ScorePct = patch.ScorePct
			}
			st.Steps[key] = cur
		}
	}
	return s.SaveStatus(ctx, tenantID, st)
}

func (s *Service) SaveStatus(ctx context.Context, tenantID uuid.UUID, st OnboardingState) error {
	var settings []byte
	_ = s.pool.QueryRow(ctx, `SELECT settings FROM tenants WHERE id=$1`, tenantID).Scan(&settings)
	root := map[string]interface{}{}
	if len(settings) > 0 {
		_ = json.Unmarshal(settings, &root)
	}
	root["onboarding"] = st
	b, _ := json.Marshal(root)
	_, err := s.pool.Exec(ctx, `UPDATE tenants SET settings=$1, updated_at=NOW() WHERE id=$2`, b, tenantID)
	return err
}

func (s *Service) CompleteSetup(ctx context.Context, tenantID uuid.UUID) error {
	st, err := s.GetStatus(ctx, tenantID)
	if err != nil {
		return err
	}
	if err := s.ValidateGates(ctx, tenantID, st); err != nil {
		return err
	}
	st.SetupComplete = true
	st.CurrentStep = "complete"
	return s.SaveStatus(ctx, tenantID, st)
}

type GateError struct {
	Step string
	Msg  string
}

func (e GateError) Error() string { return e.Msg }

func (s *Service) ValidateGates(ctx context.Context, tenantID uuid.UUID, st OnboardingState) error {
	if st.Steps == nil {
		st.Steps = defaultState().Steps
	}
	catalogStep := st.Steps["catalog_review"]
	minCat := catalogStep.MinRequired
	if minCat == 0 {
		minCat = 10
	}
	if catalogStep.ApprovedCount < minCat {
		return GateError{Step: "catalog_review", Msg: fmt.Sprintf("need at least %d approved catalog entities", minCat)}
	}
	kpiStep := st.Steps["kpis"]
	if !kpiStep.Done {
		return GateError{Step: "kpis", Msg: "approve at least one KPI"}
	}
	goldenStep := st.Steps["golden_test"]
	minGolden := goldenStep.MinRequired
	if minGolden == 0 {
		minGolden = 70
	}
	if goldenStep.ScorePct == nil || *goldenStep.ScorePct < float64(minGolden) {
		return GateError{Step: "golden_test", Msg: fmt.Sprintf("golden test score must be >= %d%%", minGolden)}
	}
	return nil
}

func (s *Service) IsChatAllowed(ctx context.Context, tenantID uuid.UUID) (bool, error) {
	st, err := s.GetStatus(ctx, tenantID)
	if err != nil {
		return false, err
	}
	return st.SetupComplete, nil
}

func NextRoute(st OnboardingState) string {
	if st.SetupComplete {
		return "/chat"
	}
	switch st.CurrentStep {
	case "", "welcome":
		return "/setup/connect"
	case "connect":
		return "/setup/connector"
	case "connector":
		return "/setup/discovery"
	case "discovery":
		return "/setup/catalog"
	case "catalog_review":
		return "/setup/kpis"
	case "kpis":
		return "/setup/validate"
	case "golden_test":
		return "/setup/complete"
	default:
		return "/setup/welcome"
	}
}
