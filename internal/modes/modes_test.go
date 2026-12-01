package modes

import (
	"strings"
	"testing"

	"ideatree/internal/store"
)

func TestPromptGuidanceModesAndTriggers(t *testing.T) {
	for _, m := range []store.Mode{store.ModeDivergent, store.ModeDevilAdvocate, store.ModeConvergent} {
		g, err := PromptGuidance(m, TriggerNone)
		if err != nil {
			t.Fatalf("PromptGuidance(%s) failed: %v", m, err)
		}
		if !strings.Contains(g, string(m)) {
			t.Fatalf("expected guidance to mention mode %s", m)
		}
	}

	g, err := PromptGuidance(store.ModeDevilAdvocate, TriggerPremortem)
	if err != nil {
		t.Fatalf("PromptGuidance with trigger failed: %v", err)
	}
	if !strings.Contains(g, "premortem") {
		t.Fatalf("expected trigger instruction in guidance")
	}

	if _, err := PromptGuidance(store.ModeDivergent, Trigger("invalid")); err == nil {
		t.Fatalf("expected error for invalid trigger")
	}
}
