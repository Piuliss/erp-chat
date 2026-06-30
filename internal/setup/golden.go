package setup

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"

	"github.com/google/uuid"
)

type GoldenQuestion struct {
	ID       string `json:"id"`
	Question string `json:"question"`
	Module   string `json:"module,omitempty"`
}

type GoldenRunResult struct {
	QuestionID string `json:"question_id"`
	Question   string `json:"question"`
	AnswerText string `json:"answer_text"`
	Route      string `json:"route"`
	Useful     *bool  `json:"useful,omitempty"`
}

type GoldenService struct {
	mu      sync.RWMutex
	ratings map[string]map[string]bool // tenantID -> questionID -> useful
}

func NewGoldenService() *GoldenService {
	return &GoldenService{ratings: make(map[string]map[string]bool)}
}

func (g *GoldenService) LoadQuestions(connectorType string) ([]GoldenQuestion, error) {
	name := "golden_generic.json"
	if connectorType == "lumi" {
		name = "golden_lumi.json"
	}
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return nil, fmt.Errorf("caller")
	}
	path := filepath.Join(filepath.Dir(file), name)
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var list []GoldenQuestion
	if err := json.Unmarshal(raw, &list); err != nil {
		return nil, err
	}
	return list, nil
}

func (g *GoldenService) Rate(tenantID uuid.UUID, questionID string, useful bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	key := tenantID.String()
	if g.ratings[key] == nil {
		g.ratings[key] = make(map[string]bool)
	}
	g.ratings[key][questionID] = useful
}

func (g *GoldenService) ScorePct(tenantID uuid.UUID, connectorType string) (float64, int, error) {
	questions, err := g.LoadQuestions(connectorType)
	if err != nil {
		return 0, 0, err
	}
	if len(questions) == 0 {
		return 0, 0, nil
	}
	g.mu.RLock()
	defer g.mu.RUnlock()
	rated := g.ratings[tenantID.String()]
	if len(rated) == 0 {
		return 0, 0, nil
	}
	useful := 0
	for _, q := range questions {
		if v, ok := rated[q.ID]; ok && v {
			useful++
		}
	}
	total := len(rated)
	if total == 0 {
		return 0, 0, nil
	}
	return float64(useful) / float64(len(questions)) * 100, total, nil
}

func (g *GoldenService) PersistScore(ctx context.Context, svc *Service, tenantID uuid.UUID, score float64) error {
	st, err := svc.GetStatus(ctx, tenantID)
	if err != nil {
		return err
	}
	step := st.Steps["golden_test"]
	step.ScorePct = &score
	if score >= float64(step.MinRequired) {
		step.Done = true
	}
	st.Steps["golden_test"] = step
	st.CurrentStep = "golden_test"
	return svc.SaveStatus(ctx, tenantID, st)
}
