package tui

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"ideatree/internal/exporter"
	"ideatree/internal/modes"
	"ideatree/internal/store"
)

type watchEventMsg struct {
	ev store.WatchEvent
	ok bool
}

type actionResultMsg struct {
	tree  *store.Tree
	flash string
	err   error
}

type Model struct {
	store      *store.Store
	workDir    string
	tree       *store.Tree
	flat       []store.FlatNode
	cursor     int
	selectedID string

	width  int
	height int

	watchCh <-chan store.WatchEvent
	cancel  context.CancelFunc

	flash      string
	flashIsErr bool
}

func NewModel(st *store.Store, workDir string) (*Model, error) {
	ctx, cancel := context.WithCancel(context.Background())
	watchCh, err := st.Watch(ctx)
	if err != nil {
		cancel()
		return nil, err
	}

	m := &Model{
		store:   st,
		workDir: workDir,
		width:   100,
		height:  30,
		watchCh: watchCh,
		cancel:  cancel,
	}

	if tr, loadErr := st.Load(); loadErr == nil {
		m.applyTree(tr)
	} else if !errors.Is(loadErr, store.ErrNotFound) {
		m.setFlash(loadErr.Error(), true)
	}

	return m, nil
}

func Run(st *store.Store, workDir string) error {
	m, err := NewModel(st, workDir)
	if err != nil {
		return err
	}
	defer m.Close()

	p := tea.NewProgram(m, tea.WithAltScreen())
	_, err = p.Run()
	return err
}

func (m *Model) Close() {
	if m.cancel != nil {
		m.cancel()
	}
}

func (m *Model) Init() tea.Cmd {
	return waitForWatchEvent(m.watchCh)
}

func waitForWatchEvent(ch <-chan store.WatchEvent) tea.Cmd {
	if ch == nil {
		return nil
	}
	return func() tea.Msg {
		ev, ok := <-ch
		return watchEventMsg{ev: ev, ok: ok}
	}
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case watchEventMsg:
		if !msg.ok {
			return m, nil
		}
		if msg.ev.Err != nil {
			m.setFlash("Watch: "+msg.ev.Err.Error(), true)
		} else if msg.ev.Tree != nil {
			if m.tree == nil || msg.ev.Tree.Rev != m.tree.Rev {
				m.applyTree(msg.ev.Tree)
			}
		}
		return m, waitForWatchEvent(m.watchCh)

	case actionResultMsg:
		if msg.err != nil {
			m.setFlash(msg.err.Error(), true)
			return m, nil
		}
		if msg.tree != nil {
			m.applyTree(msg.tree)
		}
		if msg.flash != "" {
			m.setFlash(msg.flash, false)
		}
		return m, nil

	case tea.KeyMsg:
		return m.handleKey(msg)
	}

	return m, nil
}

func (m *Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		m.Close()
		return m, tea.Quit

	case "j", "down":
		m.moveCursor(1)
		return m, nil

	case "k", "up":
		m.moveCursor(-1)
		return m, nil

	case "g", "home":
		if len(m.flat) > 0 {
			m.cursor = 0
			m.selectedID = m.flat[0].Node.ID
		}
		return m, nil

	case "G", "end":
		if len(m.flat) > 0 {
			m.cursor = len(m.flat) - 1
			m.selectedID = m.flat[m.cursor].Node.ID
		}
		return m, nil

	case "r":
		return m, m.reloadCmd()

	case "enter":
		node := m.selectedNode()
		if node == nil {
			return m, nil
		}
		id := node.ID
		return m, m.mutateCmd(fmt.Sprintf("Foco definido -> %s", id), func(tr *store.Tree) error {
			return tr.SetActiveNode(id)
		})

	case "a":
		return m.setStatusCmd(store.StatusAccepted, "Aceito no Scratchpad")

	case "x":
		return m.setStatusCmd(store.StatusPruned, "Ramo podado")

	case "o":
		return m.setStatusCmd(store.StatusOpen, "Reaberto")

	case "m":
		if m.tree == nil {
			return m, nil
		}
		next := store.NextMode(m.tree.Mode)
		label := modes.SpecFor(next).Label
		return m, m.mutateCmd(fmt.Sprintf("Modo -> %s", label), func(tr *store.Tree) error {
			return tr.SetMode(next)
		})

	case "e":
		if m.tree == nil {
			return m, nil
		}
		return m, m.exportSpecCmd()
	}

	return m, nil
}

func (m *Model) setStatusCmd(status store.NodeStatus, actionLabel string) (tea.Model, tea.Cmd) {
	node := m.selectedNode()
	if node == nil {
		return m, nil
	}
	id := node.ID
	st := status
	return m, m.mutateCmd(fmt.Sprintf("%s: %s", actionLabel, id), func(tr *store.Tree) error {
		_, err := tr.UpdateNode(id, store.NodePatch{Status: &st})
		return err
	})
}

func (m *Model) mutateCmd(flash string, fn func(*store.Tree) error) tea.Cmd {
	st := m.store
	return func() tea.Msg {
		tr, err := st.Mutate(fn)
		return actionResultMsg{tree: tr, flash: flash, err: err}
	}
}

func (m *Model) reloadCmd() tea.Cmd {
	st := m.store
	return func() tea.Msg {
		tr, err := st.Load()
		if err != nil {
			return actionResultMsg{err: err}
		}
		return actionResultMsg{tree: tr, flash: fmt.Sprintf("Recarregado (rev %d)", tr.Rev)}
	}
}

func (m *Model) exportSpecCmd() tea.Cmd {
	st := m.store
	outPath := filepath.Join(m.workDir, "SPEC.md")
	return func() tea.Msg {
		tr, err := st.Load()
		if err != nil {
			return actionResultMsg{err: err}
		}
		res, err := exporter.WriteSpec(tr, outPath)
		if err != nil {
			return actionResultMsg{err: err}
		}
		return actionResultMsg{
			tree:  tr,
			flash: fmt.Sprintf("SPEC.md exportado (%d aceitos, %d riscos)", res.AcceptedCount, res.OpenRisks),
		}
	}
}

func (m *Model) moveCursor(delta int) {
	if len(m.flat) == 0 {
		return
	}
	m.cursor += delta
	if m.cursor < 0 {
		m.cursor = 0
	}
	if m.cursor >= len(m.flat) {
		m.cursor = len(m.flat) - 1
	}
	m.selectedID = m.flat[m.cursor].Node.ID
}

func (m *Model) applyTree(tr *store.Tree) {
	m.tree = tr
	m.flat = tr.FlattenDFS()
	if len(m.flat) == 0 {
		m.cursor = 0
		m.selectedID = ""
		return
	}

	target := m.selectedID
	if target == "" {
		target = tr.ActiveNodeID
	}
	for i, fn := range m.flat {
		if fn.Node.ID == target {
			m.cursor = i
			m.selectedID = target
			return
		}
	}
	if m.cursor >= len(m.flat) {
		m.cursor = len(m.flat) - 1
	}
	if m.cursor < 0 {
		m.cursor = 0
	}
	m.selectedID = m.flat[m.cursor].Node.ID
}

func (m *Model) selectedNode() *store.Node {
	if len(m.flat) == 0 || m.cursor < 0 || m.cursor >= len(m.flat) {
		return nil
	}
	return m.flat[m.cursor].Node
}

func (m *Model) setFlash(text string, isErr bool) {
	m.flash = text
	m.flashIsErr = isErr
}

func (m *Model) View() string {
	if m.tree == nil {
		return m.renderWaitingView()
	}

	totalW := max(40, m.width)
	totalH := max(14, m.height)

	header := m.renderHeader(totalW)
	footer := m.renderFooter(totalW)

	headerH := lipgloss.Height(header)
	footerH := lipgloss.Height(footer)
	bodyH := max(8, totalH-headerH-footerH)

	var body string
	if totalW >= 76 {
		leftW := int(float64(totalW) * 0.52)
		rightW := totalW - leftW

		leftPanel := m.renderTreePanel(leftW, bodyH)

		detailH := bodyH / 2
		scratchH := bodyH - detailH
		detailPanel := m.renderDetailPanel(rightW, detailH)
		scratchPanel := m.renderScratchpadPanel(rightW, scratchH)
		rightCol := lipgloss.JoinVertical(lipgloss.Left, detailPanel, scratchPanel)

		body = lipgloss.JoinHorizontal(lipgloss.Top, leftPanel, rightCol)
	} else {
		treeH := max(6, bodyH/2)
		remH := max(4, bodyH-treeH)
		detailH := max(3, remH/2)
		scratchH := max(3, remH-detailH)

		body = lipgloss.JoinVertical(
			lipgloss.Left,
			m.renderTreePanel(totalW, treeH),
			m.renderDetailPanel(totalW, detailH),
			m.renderScratchpadPanel(totalW, scratchH),
		)
	}

	return lipgloss.JoinVertical(lipgloss.Left, header, body, footer)
}

func (m *Model) renderWaitingView() string {
	box := panelActiveStyle.Width(min(74, max(44, m.width-4))).Render(strings.Join([]string{
		panelTitleStyle.Render("ideatree · Watch Mode"),
		"",
		"Aguardando sessao em:",
		lipgloss.NewStyle().Foreground(colorCyan).Render(m.store.Path()),
		"",
		mutedStyle.Render("Inicie pela linha de comando:"),
		"  ideatree init \"Seu tema aqui\"",
		"",
		mutedStyle.Render("Ou pela sua AI CLI conectada ao MCP:"),
		"  init_session(topic: \"Seu tema aqui\")",
		"",
		mutedStyle.Render("Pressione 'q' para sair."),
	}, "\n"))
	return "\n" + lipgloss.PlaceHorizontal(max(44, m.width), lipgloss.Center, box)
}

func (m *Model) renderHeader(width int) string {
	accepted, open, pruned := 0, 0, 0
	for _, fn := range m.flat {
		switch {
		case fn.Node.Status == store.StatusPruned:
			pruned++
		case fn.EffectivelyPruned:
			continue
		case fn.Node.Status == store.StatusAccepted:
			accepted++
		default:
			open++
		}
	}

	title := lipgloss.NewStyle().Bold(true).Foreground(colorText).Render("ideatree") +
		mutedStyle.Render(" · ") +
		lipgloss.NewStyle().Foreground(colorText).Render(truncateRunes(m.tree.Topic, max(12, width-48)))

	stats := mutedStyle.Render(fmt.Sprintf("rev %d  ★%d  ○%d  ✕%d", m.tree.Rev, accepted, open, pruned))
	badge := modeBadge(m.tree.Mode)

	left := title
	right := stats + "  " + badge
	gap := width - lipgloss.Width(left) - lipgloss.Width(right) - 2
	if gap < 1 {
		return headerStyle.Width(width).Render(left + "\n" + right)
	}
	return headerStyle.Width(width).Render(left + strings.Repeat(" ", gap) + right)
}

func (m *Model) renderTreePanel(width, height int) string {
	innerW := max(12, width-4)
	innerH := max(3, height-4)

	posLabel := fmt.Sprintf(" (%d)", len(m.flat))
	if len(m.flat) > 0 {
		posLabel = fmt.Sprintf(" (%d/%d)", m.cursor+1, len(m.flat))
	}
	title := panelTitleStyle.Render("Arvore de Ideias") + mutedStyle.Render(posLabel)
	content := renderTreeLines(m.tree, m.flat, m.cursor, innerW, innerH)

	return panelActiveStyle.
		Width(max(14, width-2)).
		Height(max(4, height-2)).
		Render(title + "\n" + content)
}

func (m *Model) renderDetailPanel(width, height int) string {
	innerW := max(12, width-4)
	innerH := max(3, height-4)

	node := m.selectedNode()
	if node == nil {
		return panelStyle.Width(max(14, width-2)).Height(max(4, height-2)).Render(panelTitleStyle.Render("Detalhe"))
	}

	glyph, gStyle := typeGlyphAndStyle(node.Type)
	pathNodes := m.tree.PathToRoot(node.ID)
	crumbs := make([]string, 0, len(pathNodes))
	for _, p := range pathNodes {
		crumbs = append(crumbs, p.ID)
	}

	lines := []string{
		panelTitleStyle.Render("Detalhe do No") + "  " + mutedStyle.Render(strings.Join(crumbs, " › ")),
		fmt.Sprintf("%s %s · %s · %s", gStyle.Render(glyph), lipgloss.NewStyle().Bold(true).Render(node.ID), strings.ToUpper(string(node.Type)), statusBadge(node.Status)),
		lipgloss.NewStyle().Bold(true).Foreground(colorText).Render(wrapText(node.Title, innerW)),
	}

	if node.Summary != "" {
		lines = append(lines, "", mutedStyle.Render(wrapText(node.Summary, innerW)))
	}

	rendered := strings.Join(lines, "\n")
	renderedLines := strings.Split(rendered, "\n")
	if len(renderedLines) > innerH+1 {
		renderedLines = renderedLines[:innerH+1]
		renderedLines[len(renderedLines)-1] = mutedStyle.Render("…")
	}

	return panelStyle.
		Width(max(14, width-2)).
		Height(max(4, height-2)).
		Render(strings.Join(renderedLines, "\n"))
}

func (m *Model) renderScratchpadPanel(width, height int) string {
	innerW := max(12, width-4)
	innerH := max(2, height-4)

	accepted := m.tree.AcceptedNodes()
	var items []*store.Node
	for _, n := range accepted {
		if n.ParentID != nil {
			items = append(items, n)
		}
	}

	title := panelTitleStyle.Render("Scratchpad Vivo (Aceitos)") + mutedStyle.Render(fmt.Sprintf(" (%d)", len(items)))
	lines := []string{title}

	if len(items) == 0 {
		lines = append(lines, mutedStyle.Render("Pressione 'a' em um no para promover decisoes ao Scratchpad."))
	} else {
		for _, n := range items {
			if len(lines)-1 >= innerH {
				lines = append(lines, mutedStyle.Render(fmt.Sprintf("… +%d aceitos", len(items)-(len(lines)-1))))
				break
			}
			line := acceptedMarkStyle.Render("★") + " " +
				mutedStyle.Render(n.ID) + " " +
				lipgloss.NewStyle().Foreground(colorText).Render(truncateRunes(n.Title, max(10, innerW-8)))
			lines = append(lines, line)
		}
	}

	return panelStyle.
		Width(max(14, width-2)).
		Height(max(4, height-2)).
		Render(strings.Join(lines, "\n"))
}

func (m *Model) renderFooter(width int) string {
	help := "j/k navegar · Enter foco · a aceitar · x podar · o reabrir · m modo · e SPEC.md · q sair"
	if m.flash != "" {
		st := flashOKStyle
		if m.flashIsErr {
			st = flashErrStyle
		}
		return footerStyle.Width(width).Render(st.Render(truncateRunes(m.flash, width-2)) + "\n" + truncateRunes(help, width-2))
	}
	return footerStyle.Width(width).Render(truncateRunes(help, width-2))
}
