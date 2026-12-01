package tui

import (
	"github.com/charmbracelet/lipgloss"

	"ideatree/internal/store"
)

var (
	colorPrimary   = lipgloss.Color("#7C3AED")
	colorCyan      = lipgloss.Color("#06B6D4")
	colorGreen     = lipgloss.Color("#22C55E")
	colorRed       = lipgloss.Color("#EF4444")
	colorYellow    = lipgloss.Color("#EAB308")
	colorMuted     = lipgloss.Color("#6B7280")
	colorBorder    = lipgloss.Color("#374151")
	colorBorderAct = lipgloss.Color("#7C3AED")
	colorText      = lipgloss.Color("#F3F4F6")
	colorSubtext   = lipgloss.Color("#9CA3AF")
	colorHighlight = lipgloss.Color("#1F2937")

	headerStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorText).
			Padding(0, 1)

	panelStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colorBorder).
			Padding(0, 1)

	panelActiveStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(colorBorderAct).
				Padding(0, 1)

	panelTitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorPrimary)

	selectedRowStyle = lipgloss.NewStyle().
				Background(colorHighlight).
				Bold(true)

	prunedTextStyle = lipgloss.NewStyle().
			Foreground(colorMuted).
			Faint(true).
			Strikethrough(true)

	mutedStyle = lipgloss.NewStyle().
			Foreground(colorSubtext)

	footerStyle = lipgloss.NewStyle().
			Foreground(colorSubtext).
			Padding(0, 1)

	flashOKStyle = lipgloss.NewStyle().
			Foreground(colorGreen).
			Bold(true)

	flashErrStyle = lipgloss.NewStyle().
			Foreground(colorRed).
			Bold(true)

	activeBadgeStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#0B0F19")).
				Background(colorCyan).
				Bold(true).
				Padding(0, 1)

	acceptedMarkStyle = lipgloss.NewStyle().
				Foreground(colorGreen).
				Bold(true)
)

func modeBadge(m store.Mode) string {
	switch m {
	case store.ModeDevilAdvocate:
		return lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFFFFF")).
			Background(colorRed).
			Bold(true).
			Padding(0, 1).
			Render("ADVOGADO DO DIABO")
	case store.ModeConvergent:
		return lipgloss.NewStyle().
			Foreground(lipgloss.Color("#0B0F19")).
			Background(colorGreen).
			Bold(true).
			Padding(0, 1).
			Render("CONVERGENTE")
	default:
		return lipgloss.NewStyle().
			Foreground(lipgloss.Color("#0B0F19")).
			Background(colorCyan).
			Bold(true).
			Padding(0, 1).
			Render("DIVERGENTE")
	}
}

func typeGlyphAndStyle(t store.NodeType) (string, lipgloss.Style) {
	switch t {
	case store.NodeTypeRoot:
		return "◈", lipgloss.NewStyle().Foreground(colorPrimary).Bold(true)
	case store.NodeTypeDecision:
		return "✓", lipgloss.NewStyle().Foreground(colorGreen).Bold(true)
	case store.NodeTypeCritique:
		return "▲", lipgloss.NewStyle().Foreground(colorRed).Bold(true)
	case store.NodeTypeQuestion:
		return "?", lipgloss.NewStyle().Foreground(colorYellow).Bold(true)
	default:
		return "✦", lipgloss.NewStyle().Foreground(colorCyan)
	}
}

func statusBadge(s store.NodeStatus) string {
	switch s {
	case store.StatusAccepted:
		return lipgloss.NewStyle().Foreground(colorGreen).Bold(true).Render("ACCEPTED")
	case store.StatusPruned:
		return lipgloss.NewStyle().Foreground(colorMuted).Faint(true).Render("PRUNED")
	default:
		return lipgloss.NewStyle().Foreground(colorYellow).Render("OPEN")
	}
}
