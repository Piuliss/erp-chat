package setup

import "testing"

func TestNextRouteSetupComplete(t *testing.T) {
	if got := NextRoute(OnboardingState{SetupComplete: true}); got != "/chat" {
		t.Fatalf("got %s want /chat", got)
	}
}

func TestNextRouteByStep(t *testing.T) {
	cases := map[string]string{
		"welcome":        "/setup/connect",
		"connect":        "/setup/connector",
		"connector":      "/setup/discovery",
		"discovery":      "/setup/catalog",
		"catalog_review": "/setup/kpis",
		"kpis":           "/setup/validate",
		"golden_test":    "/setup/complete",
	}
	for step, want := range cases {
		st := OnboardingState{CurrentStep: step}
		if got := NextRoute(st); got != want {
			t.Fatalf("step %s: got %s want %s", step, got, want)
		}
	}
}
