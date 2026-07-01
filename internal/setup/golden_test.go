package setup

import (
	"testing"

	"github.com/google/uuid"
)

func TestGoldenLoadQuestionsLumi(t *testing.T) {
	g := NewGoldenService()
	qs, err := g.LoadQuestions("lumi")
	if err != nil {
		t.Fatal(err)
	}
	if len(qs) < 1 {
		t.Fatal("expected at least one golden question for lumi")
	}
	if qs[0].ID == "" || qs[0].Question == "" {
		t.Fatal("golden question must have id and question")
	}
}

func TestGoldenScorePct(t *testing.T) {
	g := NewGoldenService()
	tid := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	qs, err := g.LoadQuestions("lumi")
	if err != nil {
		t.Fatal(err)
	}
	if len(qs) < 2 {
		t.Skip("need at least 2 questions for score test")
	}
	g.Rate(tid, qs[0].ID, true)
	g.Rate(tid, qs[1].ID, false)
	pct, rated, err := g.ScorePct(tid, "lumi")
	if err != nil {
		t.Fatal(err)
	}
	if rated != 2 {
		t.Fatalf("rated=%d want 2", rated)
	}
	want := 100.0 / float64(len(qs))
	if pct != want {
		t.Fatalf("score pct=%v want %v", pct, want)
	}
}

func TestGoldenScorePctNoRatings(t *testing.T) {
	g := NewGoldenService()
	tid := uuid.New()
	pct, rated, err := g.ScorePct(tid, "lumi")
	if err != nil {
		t.Fatal(err)
	}
	if pct != 0 || rated != 0 {
		t.Fatalf("expected 0,0 got %v,%d", pct, rated)
	}
}
