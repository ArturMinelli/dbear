package ui

import (
	"dbear/internal/config"
	"fmt"
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func itoa(i int) string { return strconv.Itoa(i) }

type match struct {
	idx int
	pos map[int]bool // highlighted rune positions in the name
}

// fuzzy reports whether q is a subsequence of s (case-insensitive) and where.
func fuzzy(q, s string) (map[int]bool, bool) {
	pos := map[int]bool{}
	qr, sr := []rune(strings.ToLower(q)), []rune(strings.ToLower(s))
	j := 0
	for i := 0; i < len(sr) && j < len(qr); i++ {
		if sr[i] == qr[j] {
			pos[i] = true
			j++
		}
	}
	return pos, j == len(qr)
}

type selectorModel struct {
	conns     []config.Connection
	input     textinput.Model
	matches   []match
	cursor    int
	offset    int
	w, h      int
	title     string
	choice    string
	cancelled bool
}

func newSelector(conns []config.Connection, title string) selectorModel {
	in := textinput.New()
	in.Prompt = ""
	in.Placeholder = "type to filter…"
	in.PlaceholderStyle = sFaint
	in.Focus()
	m := selectorModel{conns: conns, input: in, title: title, w: 80, h: 24}
	m.refilter()
	return m
}

func (m *selectorModel) refilter() {
	q := strings.TrimSpace(m.input.Value())
	m.matches = m.matches[:0]
	for i, c := range m.conns {
		if q == "" {
			m.matches = append(m.matches, match{idx: i})
		} else if pos, ok := fuzzy(q, c.Name); ok {
			m.matches = append(m.matches, match{idx: i, pos: pos})
		} else if _, ok := fuzzy(q, c.Name+" "+c.Type+" "+c.Host+" "+c.Database); ok {
			m.matches = append(m.matches, match{idx: i})
		}
	}
	m.move(0)
}

func (m *selectorModel) rows() int { return max(3, m.h-11) }

func (m *selectorModel) move(d int) {
	m.cursor = max(0, min(m.cursor+d, len(m.matches)-1))
	if m.cursor < m.offset {
		m.offset = m.cursor
	}
	if r := m.rows(); m.cursor >= m.offset+r {
		m.offset = m.cursor - r + 1
	}
	m.offset = max(0, m.offset)
}

func (m selectorModel) Init() tea.Cmd { return textinput.Blink }

func (m selectorModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
		m.move(0)
		return m, nil
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			m.cancelled = true
			return m, tea.Quit
		case "esc":
			if m.input.Value() != "" {
				m.input.SetValue("")
				m.refilter()
				return m, nil
			}
			m.cancelled = true
			return m, tea.Quit
		case "enter":
			if len(m.matches) > 0 {
				m.choice = m.conns[m.matches[m.cursor].idx].Name
				return m, tea.Quit
			}
			return m, nil
		case "up", "ctrl+p":
			m.move(-1)
			return m, nil
		case "down", "ctrl+n":
			m.move(1)
			return m, nil
		case "pgup":
			m.move(-m.rows())
			return m, nil
		case "pgdown":
			m.move(m.rows())
			return m, nil
		case "home":
			m.move(-len(m.matches))
			return m, nil
		case "end":
			m.move(len(m.matches))
			return m, nil
		}
	}
	before := m.input.Value()
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	if m.input.Value() != before {
		m.refilter()
	}
	return m, cmd
}

func (m selectorModel) View() string {
	iw := inner(m.w)
	count := sDim.Render(fmt.Sprintf("%d/%d", len(m.matches), len(m.conns)))
	m.input.Width = max(8, iw-lipgloss.Width(count)-4)
	filter := sAccent.Render("/ ") + m.input.View()
	filter += strings.Repeat(" ", max(1, iw-lipgloss.Width(filter)-lipgloss.Width(count))) + count

	var lines []string
	if len(m.matches) == 0 {
		lines = append(lines, "", sDim.Render("  No connections match “"+m.input.Value()+"”."), sFaint.Render("  Press esc to clear the filter."))
	}
	nameW := 8
	for _, c := range m.conns {
		nameW = max(nameW, min(lipgloss.Width(c.Name), iw/3))
	}
	end := min(len(m.matches), m.offset+m.rows())
	for i := m.offset; i < end; i++ {
		mt := m.matches[i]
		c := m.conns[mt.idx]
		sel := i == m.cursor
		var name strings.Builder
		for j, r := range []rune(c.Name) {
			st := sBold
			if !sel {
				st = lipgloss.NewStyle().Foreground(colFg)
			}
			if mt.pos[j] {
				st = sHit
			}
			name.WriteString(st.Render(string(r)))
		}
		pad := strings.Repeat(" ", max(0, nameW-lipgloss.Width(c.Name)))
		row := " " + name.String() + pad + "  " + typeTag(c.Type) + strings.Repeat(" ", max(0, 11-len(c.Type))) +
			sDim.Render(target(c.Host, c.Port, c.Database))
		row = clip(row, iw-1)
		if sel {
			row = sAccent.Render(glyphCur) + sSelRow.Width(iw-1).Render(row)
		} else {
			row = " " + row
		}
		lines = append(lines, row)
	}
	if m.offset > 0 || end < len(m.matches) {
		lines = append(lines, sFaint.Render(fmt.Sprintf("  ↑↓ %d more", len(m.matches)-(end-m.offset))))
	}
	body := filter + "\n" + sFaint.Render(strings.Repeat("─", iw)) + "\n" + strings.Join(lines, "\n")
	return screen(m.w, m.title, "", body, hints("↑↓", "move", "enter", "select", "esc", "clear/cancel"))
}

func SelectConnection(connections []config.Connection) (string, error) {
	return SelectConnectionWithTitle(connections, "Select a connection")
}

func SelectConnectionWithTitle(connections []config.Connection, title string) (string, error) {
	if len(connections) == 0 {
		return "", fmt.Errorf("no connections available")
	}
	final, err := tea.NewProgram(newSelector(connections, title), tea.WithAltScreen()).Run()
	if err != nil {
		return "", err
	}
	fm := final.(selectorModel)
	if fm.cancelled {
		return "", fmt.Errorf("selection cancelled")
	}
	return fm.choice, nil
}
