package exporter

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"ideatree/internal/store"
)

type ExportResult struct {
	OutputPath    string `json:"output_path"`
	AcceptedCount int    `json:"accepted_count"`
	OpenRisks     int    `json:"open_risks"`
	PrunedCount   int    `json:"pruned_count"`
	Markdown      string `json:"markdown"`
}

func RenderMarkdown(tree *store.Tree) (ExportResult, error) {
	if tree == nil {
		return ExportResult{}, fmt.Errorf("tree is nil")
	}

	flat := tree.FlattenDFS()
	var accepted []store.FlatNode
	var openRisks []store.FlatNode
	var pruned []store.FlatNode

	for _, fn := range flat {
		if fn.Node.Status == store.StatusPruned {
			pruned = append(pruned, fn)
			continue
		}
		if fn.EffectivelyPruned {
			continue
		}
		if fn.Node.Status == store.StatusAccepted {
			accepted = append(accepted, fn)
		} else if fn.Node.Status == store.StatusOpen &&
			(fn.Node.Type == store.NodeTypeCritique || fn.Node.Type == store.NodeTypeQuestion) {
			openRisks = append(openRisks, fn)
		}
	}

	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\n", tree.Topic)
	fmt.Fprintf(&b, "> Gerado automaticamente pelo `ideatree` em %s (rev %d).\n\n",
		time.Now().Format("2006-01-02 15:04"), tree.Rev)

	if root, ok := tree.Nodes[tree.RootID()]; ok && root != nil && root.Summary != "" {
		b.WriteString("## Contexto\n\n")
		b.WriteString(root.Summary)
		b.WriteString("\n\n")
	}

	b.WriteString("## Decisoes e Direcoes Aceitas\n\n")
	decisionCount := 0
	for _, fn := range accepted {
		if fn.Node.ParentID == nil {
			continue
		}
		decisionCount++
		indent := strings.Repeat("  ", max(0, fn.Depth-1))
		tag := labelForType(fn.Node.Type)
		if fn.Node.Summary != "" {
			fmt.Fprintf(&b, "%s- **[%s] %s** (`%s`): %s\n", indent, tag, fn.Node.Title, fn.Node.ID, fn.Node.Summary)
		} else {
			fmt.Fprintf(&b, "%s- **[%s] %s** (`%s`)\n", indent, tag, fn.Node.Title, fn.Node.ID)
		}
	}
	if decisionCount == 0 {
		b.WriteString("_Nenhum no filho marcado como `accepted` ainda._\n")
	}
	b.WriteString("\n")

	if len(openRisks) > 0 {
		b.WriteString("## Riscos e Perguntas em Aberto\n\n")
		for _, fn := range openRisks {
			tag := labelForType(fn.Node.Type)
			if fn.Node.Summary != "" {
				fmt.Fprintf(&b, "- **[%s] %s** (`%s`): %s\n", tag, fn.Node.Title, fn.Node.ID, fn.Node.Summary)
			} else {
				fmt.Fprintf(&b, "- **[%s] %s** (`%s`)\n", tag, fn.Node.Title, fn.Node.ID)
			}
		}
		b.WriteString("\n")
	}

	if len(pruned) > 0 {
		b.WriteString("## Caminhos Descartados\n\n")
		for _, fn := range pruned {
			if fn.Node.Summary != "" {
				fmt.Fprintf(&b, "- ~~%s~~ (`%s`) — %s\n", fn.Node.Title, fn.Node.ID, fn.Node.Summary)
			} else {
				fmt.Fprintf(&b, "- ~~%s~~ (`%s`)\n", fn.Node.Title, fn.Node.ID)
			}
		}
		b.WriteString("\n")
	}

	return ExportResult{
		AcceptedCount: decisionCount,
		OpenRisks:     len(openRisks),
		PrunedCount:   len(pruned),
		Markdown:      b.String(),
	}, nil
}

func WriteSpec(tree *store.Tree, outputPath string) (ExportResult, error) {
	res, err := RenderMarkdown(tree)
	if err != nil {
		return ExportResult{}, err
	}

	if dir := filepath.Dir(outputPath); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return ExportResult{}, fmt.Errorf("create output dir: %w", err)
		}
	}

	if err := os.WriteFile(outputPath, []byte(res.Markdown), 0o644); err != nil {
		return ExportResult{}, fmt.Errorf("write spec file: %w", err)
	}
	res.OutputPath = outputPath
	return res, nil
}

func labelForType(t store.NodeType) string {
	switch t {
	case store.NodeTypeDecision:
		return "Decisao"
	case store.NodeTypeIdea:
		return "Ideia"
	case store.NodeTypeCritique:
		return "Critica"
	case store.NodeTypeQuestion:
		return "Pergunta"
	default:
		return string(t)
	}
}
