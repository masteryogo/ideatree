package store

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func TestInitLoadAndAddNodes(t *testing.T) {
	dir := t.TempDir()
	s := New(DefaultPath(dir))

	tree, err := s.Init("Ideatree MVP", "Pensamento em arvore no terminal", false)
	if err != nil {
		t.Fatalf("Init failed: %v", err)
	}
	if tree.Rev != 1 || tree.ActiveNodeID != "n1" || tree.Mode != ModeDivergent {
		t.Fatalf("unexpected initial tree: %+v", tree)
	}

	if _, err := s.Init("Outra", "", false); !errors.Is(err, ErrExists) {
		t.Fatalf("expected ErrExists, got: %v", err)
	}

	var added []*Node
	tree, err = s.Mutate(func(tr *Tree) error {
		var addErr error
		added, addErr = tr.AddNodes("n1", []NewNodeInput{
			{Type: NodeTypeIdea, Title: "Ideia A", Summary: "Resumo A"},
			{Type: NodeTypeDecision, Title: "Decisao B", Summary: "Resumo B", Status: StatusAccepted},
			{Type: NodeTypeCritique, Title: "Critica C", Summary: "Resumo C"},
		}, true)
		return addErr
	})
	if err != nil {
		t.Fatalf("Mutate AddNodes failed: %v", err)
	}
	if len(added) != 3 {
		t.Fatalf("expected 3 added nodes, got %d", len(added))
	}
	if tree.Rev != 2 {
		t.Fatalf("expected rev 2, got %d", tree.Rev)
	}
	if tree.ActiveNodeID != "n4" {
		t.Fatalf("expected active node n4, got %s", tree.ActiveNodeID)
	}

	children := tree.Children("n1")
	if len(children) != 3 {
		t.Fatalf("expected 3 children, got %d", len(children))
	}
	if children[0].ID != "n2" || children[1].ID != "n3" || children[2].ID != "n4" {
		t.Fatalf("unexpected child order: %v, %v, %v", children[0].ID, children[1].ID, children[2].ID)
	}

	loaded, err := s.Load()
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if loaded.Rev != 2 || len(loaded.Nodes) != 4 {
		t.Fatalf("unexpected loaded tree: rev=%d nodes=%d", loaded.Rev, len(loaded.Nodes))
	}
}

func TestPruningPropagatesToAcceptedNodes(t *testing.T) {
	dir := t.TempDir()
	s := New(DefaultPath(dir))
	if _, err := s.Init("Root", "Root summary", false); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	_, err := s.Mutate(func(tr *Tree) error {
		if _, err := tr.AddNodes("n1", []NewNodeInput{
			{Type: NodeTypeIdea, Title: "Ramo 1", Status: StatusOpen},
		}, false); err != nil {
			return err
		}
		if _, err := tr.AddNodes("n2", []NewNodeInput{
			{Type: NodeTypeDecision, Title: "Subdecisao aceita", Status: StatusAccepted},
		}, false); err != nil {
			return err
		}
		pruned := StatusPruned
		_, err := tr.UpdateNode("n2", NodePatch{Status: &pruned})
		return err
	})
	if err != nil {
		t.Fatalf("Mutate failed: %v", err)
	}

	loaded, err := s.Load()
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if !loaded.IsEffectivelyPruned("n3") {
		t.Fatalf("expected n3 to be effectively pruned because parent n2 is pruned")
	}

	accepted := loaded.AcceptedNodes()
	if len(accepted) != 1 || accepted[0].ID != "n1" {
		t.Fatalf("expected only root n1 in accepted nodes, got %d", len(accepted))
	}
}

func TestRootCannotBePruned(t *testing.T) {
	tr := NewTree("Root", "Summary")
	pruned := StatusPruned
	if _, err := tr.UpdateNode("n1", NodePatch{Status: &pruned}); err == nil {
		t.Fatalf("expected error when pruning root")
	}
}

func TestConcurrentMutateNoLostUpdates(t *testing.T) {
	dir := t.TempDir()
	s := New(DefaultPath(dir))
	if _, err := s.Init("Concurrency", "Testing lock + atomic replace", false); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	const workers = 12
	var wg sync.WaitGroup
	errCh := make(chan error, workers)

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			_, err := s.Mutate(func(tr *Tree) error {
				_, addErr := tr.AddNodes("n1", []NewNodeInput{
					{
						Type:    NodeTypeIdea,
						Title:   fmt.Sprintf("Worker %d", idx),
						Summary: "Concurrent write",
					},
				}, false)
				return addErr
			})
			if err != nil {
				errCh <- err
			}
		}(i)
	}

	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatalf("concurrent mutate failed: %v", err)
	}

	loaded, err := s.Load()
	if err != nil {
		t.Fatalf("Load after concurrent writes failed: %v", err)
	}
	if loaded.Rev != 1+workers {
		t.Fatalf("expected rev %d, got %d (lost update detected)", 1+workers, loaded.Rev)
	}
	if len(loaded.Nodes) != 1+workers {
		t.Fatalf("expected %d nodes, got %d", 1+workers, len(loaded.Nodes))
	}
}

func TestWatcherReceivesUpdates(t *testing.T) {
	dir := t.TempDir()
	s := New(filepath.Join(dir, ".ideas", "tree.json"))
	if _, err := s.Init("Watch Test", "Initial", false); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	events, err := s.Watch(ctx)
	if err != nil {
		t.Fatalf("Watch failed: %v", err)
	}

	// Initial snapshot (rev 1)
	select {
	case ev := <-events:
		if ev.Err != nil {
			t.Fatalf("initial watch error: %v", ev.Err)
		}
		if ev.Tree == nil || ev.Tree.Rev != 1 {
			t.Fatalf("expected initial rev 1, got %+v", ev.Tree)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("timed out waiting for initial watch event")
	}

	// Mutate to rev 2
	if _, err := s.Mutate(func(tr *Tree) error {
		return tr.SetMode(ModeDevilAdvocate)
	}); err != nil {
		t.Fatalf("Mutate failed: %v", err)
	}

	select {
	case ev := <-events:
		if ev.Err != nil {
			t.Fatalf("update watch error: %v", ev.Err)
		}
		if ev.Tree == nil || ev.Tree.Rev != 2 || ev.Tree.Mode != ModeDevilAdvocate {
			t.Fatalf("expected rev 2 devil_advocate, got %+v", ev.Tree)
		}
	case <-time.After(3 * time.Second):
		t.Fatalf("timed out waiting for watch update event")
	}
}
