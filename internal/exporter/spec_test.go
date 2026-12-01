package exporter

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ideatree/internal/store"
)

func TestWriteSpecFiltersPrunedAndIncludesAcceptedAndRisks(t *testing.T) {
	tr := store.NewTree("Ferramenta Ideatree", "Pensamento em arvore para AI CLI.")
	_, err := tr.AddNodes("n1", []store.NewNodeInput{
		{Type: store.NodeTypeDecision, Title: "MCP + TUI Watch", Summary: "Arquitetura desacoplada.", Status: store.StatusAccepted},
		{Type: store.NodeTypeIdea, Title: "Web Canvas", Summary: "Descartado por quebrar fluxo de terminal.", Status: store.StatusPruned},
		{Type: store.NodeTypeCritique, Title: "Lock no Windows", Summary: "Garantir retry em MoveFileEx.", Status: store.StatusOpen},
	}, false)
	if err != nil {
		t.Fatalf("AddNodes failed: %v", err)
	}
	// Child under pruned branch should NOT appear in accepted section even if marked accepted.
	if _, err := tr.AddNodes("n3", []store.NewNodeInput{
		{Type: store.NodeTypeDecision, Title: "React Flow", Summary: "Sub-ideia podada", Status: store.StatusAccepted},
	}, false); err != nil {
		t.Fatalf("AddNodes under pruned failed: %v", err)
	}

	outPath := filepath.Join(t.TempDir(), "SPEC.md")
	res, err := WriteSpec(tr, outPath)
	if err != nil {
		t.Fatalf("WriteSpec failed: %v", err)
	}

	if res.AcceptedCount != 1 {
		t.Fatalf("expected 1 accepted child decision, got %d", res.AcceptedCount)
	}
	if res.OpenRisks != 1 {
		t.Fatalf("expected 1 open risk, got %d", res.OpenRisks)
	}
	if res.PrunedCount != 1 {
		t.Fatalf("expected 1 pruned branch, got %d", res.PrunedCount)
	}

	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("ReadFile SPEC.md failed: %v", err)
	}
	content := string(data)
	if !strings.Contains(content, "MCP + TUI Watch") {
		t.Fatalf("expected accepted decision in SPEC.md")
	}
	if strings.Contains(content, "React Flow") {
		t.Fatalf("child of pruned branch should not appear in SPEC.md")
	}
	if !strings.Contains(content, "Lock no Windows") {
		t.Fatalf("expected open critique in risks section")
	}
	if !strings.Contains(content, "~~Web Canvas~~") {
		t.Fatalf("expected pruned item in discarded section")
	}
}
