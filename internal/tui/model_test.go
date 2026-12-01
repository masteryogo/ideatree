package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"ideatree/internal/store"
)

func TestTUIKeybindingsMutateTreeAndRender(t *testing.T) {
	dir := t.TempDir()
	st := store.New(store.DefaultPath(dir))
	if _, err := st.Init("TUI Test", "Resumo raiz", false); err != nil {
		t.Fatalf("Init failed: %v", err)
	}
	if _, err := st.Mutate(func(tr *store.Tree) error {
		_, err := tr.AddNodes("n1", []store.NewNodeInput{
			{Type: store.NodeTypeIdea, Title: "Ideia 1", Summary: "Detalhes da ideia 1"},
			{Type: store.NodeTypeCritique, Title: "Critica 1", Summary: "Possivel risco"},
		}, false)
		return err
	}); err != nil {
		t.Fatalf("Mutate failed: %v", err)
	}

	m, err := NewModel(st, dir)
	if err != nil {
		t.Fatalf("NewModel failed: %v", err)
	}
	defer m.Close()

	// Resize window
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 34})

	// Move down to n2
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	if m.selectedNode() == nil || m.selectedNode().ID != "n2" {
		t.Fatalf("expected cursor on n2, got %+v", m.selectedNode())
	}

	// Press 'a' to accept n2
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	if cmd == nil {
		t.Fatalf("expected command from 'a' key")
	}
	m.Update(cmd())

	// Press Enter to set n2 active
	_, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatalf("expected command from Enter key")
	}
	m.Update(cmd())

	// Press 'm' to cycle mode -> devil_advocate
	_, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	if cmd == nil {
		t.Fatalf("expected command from 'm' key")
	}
	m.Update(cmd())

	loaded, err := st.Load()
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if loaded.Nodes["n2"].Status != store.StatusAccepted {
		t.Fatalf("expected n2 accepted, got %s", loaded.Nodes["n2"].Status)
	}
	if loaded.ActiveNodeID != "n2" {
		t.Fatalf("expected active_node_id n2, got %s", loaded.ActiveNodeID)
	}
	if loaded.Mode != store.ModeDevilAdvocate {
		t.Fatalf("expected mode devil_advocate, got %s", loaded.Mode)
	}

	view := m.View()
	if !strings.Contains(view, "Ideia 1") || !strings.Contains(view, "ADVOGADO DO DIABO") {
		t.Fatalf("unexpected rendered view:\n%s", view)
	}
}
