package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"ideatree/internal/store"
)

func renderTreeLines(tree *store.Tree, flat []store.FlatNode, cursor int, maxWidth int, maxLines int) string {
	if tree == nil || len(flat) == 0 {
		return mutedStyle.Render("Nenhum no na arvore.")
	}
	if maxLines < 1 {
		maxLines = 1
	}

	start := 0
	if len(flat) > maxLines {
		// Keep cursor roughly centered within the visible window so it is never hidden.
		start = cursor - maxLines/2
		if start < 0 {
			start = 0
		}
		if start+maxLines > len(flat) {
			start = len(flat) - maxLines
		}
	}
	end := start + maxLines
	if end > len(flat) {
		end = len(flat)
	}

	lines := make([]string, 0, end-start)
	for i := start; i < end; i++ {
		fn := flat[i]
		isSelected := i == cursor
		isActive := fn.Node.ID == tree.ActiveNodeID

		prefix := buildTreePrefix(fn)
		glyph, gStyle := typeGlyphAndStyle(fn.Node.Type)

		cursorMark := "  "
		if isSelected {
			cursorMark = "▸ "
		}

		title := fn.Node.Title
		statusSuffix := ""
		if fn.Node.Status == store.StatusAccepted && fn.Node.ParentID != nil {
			statusSuffix = " " + acceptedMarkStyle.Render("★")
		}
		if isActive {
			statusSuffix += " " + activeBadgeStyle.Render("ATIVO")
		}

		// Estimate available characters for title to keep each row on 1 clean line.
		reserved := len([]rune(cursorMark)) + len([]rune(prefix)) + len(fn.Node.ID) + 6
		if isActive {
			reserved += 8
		}
		if fn.Node.Status == store.StatusAccepted && fn.Node.ParentID != nil {
			reserved += 2
		}
		avail := maxWidth - reserved
		if avail < 8 {
			avail = 8
		}
		title = truncateRunes(title, avail)

		var row string
		if fn.EffectivelyPruned {
			row = mutedStyle.Render(cursorMark+prefix) +
				prunedTextStyle.Render(fmt.Sprintf("%s %s %s", glyph, fn.Node.ID, title)) +
				statusSuffix
		} else {
			idPart := mutedStyle.Render(fn.Node.ID)
			row = mutedStyle.Render(cursorMark+prefix) +
				gStyle.Render(glyph) + " " +
				idPart + " " +
				lipgloss.NewStyle().Foreground(colorText).Render(title) +
				statusSuffix
		}

		if isSelected {
			row = selectedRowStyle.Width(max(10, maxWidth)).Render(row)
		}
		lines = append(lines, row)
	}

	return strings.Join(lines, "\n")
}

func buildTreePrefix(fn store.FlatNode) string {
	if fn.Depth == 0 {
		return ""
	}
	var b strings.Builder
	for _, cont := range fn.AncestorsContinue {
		if cont {
			b.WriteString("│ ")
		} else {
			b.WriteString("  ")
		}
	}
	if fn.IsLast {
		b.WriteString("└─")
	} else {
		b.WriteString("├─")
	}
	return b.String()
}

func truncateRunes(s string, maxLen int) string {
	runes := []rune(s)
	if len(runes) <= maxLen {
		return s
	}
	if maxLen <= 1 {
		return "…"
	}
	return string(runes[:maxLen-1]) + "…"
}

func wrapText(s string, width int) string {
	if width <= 4 {
		return s
	}
	paragraphs := strings.Split(s, "\n")
	var out []string
	for _, p := range paragraphs {
		words := strings.Fields(p)
		if len(words) == 0 {
			out = append(out, "")
			continue
		}
		line := words[0]
		for _, w := range words[1:] {
			if len([]rune(line))+1+len([]rune(w)) > width {
				out = append(out, line)
				line = w
			} else {
				line += " " + w
			}
		}
		out = append(out, line)
	}
	return strings.Join(out, "\n")
}
