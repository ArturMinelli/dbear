package ui

import (
	"dbear/internal/config"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type confirmModel struct {
	src, dst         config.Connection
	srcVer, dstVer   string
	yes, done, final bool
	w                int
}

func (m confirmModel) Init() tea.Cmd { return nil }

func (m confirmModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w = msg.Width
	case tea.KeyMsg:
		switch msg.String() {
		case "y", "Y":
			m.final = true
			return m, tea.Quit
		case "n", "N", "esc", "ctrl+c", "q":
			return m, tea.Quit
		case "enter":
			m.final = m.yes
			return m, tea.Quit
		case "left", "right", "tab", "h", "l":
			m.yes = !m.yes
		}
	}
	return m, nil
}

func card(label string, c config.Connection, ver string, w int, col lipgloss.Color) string {
	lines := []string{
		lipgloss.NewStyle().Foreground(col).Bold(true).Render(label),
		sBold.Render(c.Name),
		typeTag(c.Type) + " " + sDim.Render(ver),
		sDim.Render(target(c.Host, c.Port, c.Database)),
	}
	return lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(col).Padding(0, 1).Width(w).Render(strings.Join(lines, "\n"))
}

func (m confirmModel) View() string {
	iw := inner(m.w)
	var cards string
	if iw >= 60 {
		cw := (iw - 9) / 2
		cards = lipgloss.JoinHorizontal(lipgloss.Center, card("SOURCE", m.src, m.srcVer, cw, colRun), sAccent.Render("  →  "), card("DESTINATION", m.dst, m.dstVer, cw, colRed))
	} else {
		cards = card("SOURCE", m.src, m.srcVer, iw-2, colRun) + "\n" + card("DESTINATION", m.dst, m.dstVer, iw-2, colRed)
	}
	warn := sWarn.Render(glyphWarn+" Destructive: ") + sErr.Render("all data in ") + sBold.Render(m.dst.Name) + sErr.Render(" will be overwritten.")
	btn := func(label string, on bool, col lipgloss.Color) string {
		st := lipgloss.NewStyle().Padding(0, 2).Foreground(colDim).Background(colSel)
		if on {
			st = st.Foreground(colSel).Background(col).Bold(true)
		}
		return st.Render(label)
	}
	buttons := btn("Cancel", !m.yes, colAccent) + "  " + btn("Overwrite", m.yes, colRed)
	body := cards + "\n\n" + lipgloss.NewStyle().Width(iw).Render(warn) + "\n\n" + buttons
	return screen(m.w, "Confirm transfer", "", body, hints("←→", "choose", "enter", "confirm", "y/n", "yes/no", "esc", "cancel"))
}

func ConfirmTransfer(source, dest config.Connection, sourceVersion, destVersion string) (bool, error) {
	m := confirmModel{src: source, dst: dest, srcVer: sourceVersion, dstVer: destVersion, w: 80}
	final, err := tea.NewProgram(m, tea.WithAltScreen()).Run()
	if err != nil {
		return false, err
	}
	return final.(confirmModel).final, nil
}
