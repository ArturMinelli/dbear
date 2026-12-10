package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type opt struct{ label, value string }

// field is one form row: a text input, or a select when options is set.
type field struct {
	key, label, hint, placeholder string
	password, required            bool
	options                       []opt
	validate                      func(string) error
	visible                       func(vals map[string]string) bool

	input textinput.Model
	sel   int
	err   string
}

func (f *field) value() string {
	if f.options != nil {
		return f.options[f.sel].value
	}
	return strings.TrimSpace(f.input.Value())
}

func (f *field) check() {
	f.err = ""
	if f.options == nil && f.value() == "" {
		if f.required {
			f.err = "required"
		}
		return
	}
	if f.validate != nil {
		if err := f.validate(f.value()); err != nil {
			f.err = err.Error()
		}
	}
}

type formModel struct {
	title, sub string
	fields     []*field
	focus      int
	w, h       int
	submitted  bool
	cancelled  bool
}

func (m *formModel) vals() map[string]string {
	v := map[string]string{}
	for _, f := range m.fields {
		v[f.key] = f.value()
	}
	return v
}

func (m *formModel) shown(f *field) bool { return f.visible == nil || f.visible(m.vals()) }

func (m *formModel) step(d int) {
	for i := m.focus + d; i >= 0 && i < len(m.fields); i += d {
		if m.shown(m.fields[i]) {
			m.setFocus(i)
			return
		}
	}
}

func (m *formModel) setFocus(i int) {
	m.fields[m.focus].input.Blur()
	m.focus = i
	m.fields[i].input.Focus()
}

func (m *formModel) lastShown() bool {
	for _, f := range m.fields[m.focus+1:] {
		if m.shown(f) {
			return false
		}
	}
	return true
}

func (m *formModel) submit() {
	first := -1
	for i, f := range m.fields {
		if !m.shown(f) {
			continue
		}
		f.check()
		if f.err != "" && first < 0 {
			first = i
		}
	}
	if first >= 0 {
		m.setFocus(first)
		return
	}
	m.submitted = true
}

func (m formModel) Init() tea.Cmd { return textinput.Blink }

func (m formModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	f := m.fields[m.focus]
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
		return m, nil
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "esc":
			m.cancelled = true
			return m, tea.Quit
		case "tab", "down":
			f.check()
			m.step(1)
			return m, nil
		case "shift+tab", "up":
			f.check()
			m.step(-1)
			return m, nil
		case "ctrl+s":
			m.submit()
		case "enter":
			f.check()
			if f.err != "" {
				return m, nil
			}
			if m.lastShown() {
				m.submit()
			} else {
				m.step(1)
			}
		case "left", "right", " ":
			if f.options != nil {
				d := 1
				if msg.String() == "left" {
					d = len(f.options) - 1
				}
				f.sel = (f.sel + d) % len(f.options)
				return m, nil
			}
		}
		if m.submitted {
			return m, tea.Quit
		}
	}
	if f.options == nil {
		var cmd tea.Cmd
		f.input, cmd = f.input.Update(msg)
		if f.err != "" { // re-validate live once an error is showing
			f.check()
		}
		return m, cmd
	}
	return m, nil
}

func (m formModel) View() string {
	iw := inner(m.w)
	lw := 0
	for _, f := range m.fields {
		lw = max(lw, lipgloss.Width(f.label))
	}
	var lines []string
	fs, fe := 0, 0
	for i, f := range m.fields {
		if !m.shown(f) {
			continue
		}
		on := i == m.focus
		if on {
			fs = len(lines)
		}
		label := f.label
		if f.required {
			label += sErr.Render("*")
		}
		label += strings.Repeat(" ", lw+1-lipgloss.Width(label))
		mark, ls := "  ", sDim
		if on {
			mark, ls = sAccent.Render(glyphCur)+" ", sBold
		}
		var val string
		if f.options != nil {
			val = f.options[f.sel].label
			if on {
				val = sAccent.Render("‹ ") + sBold.Render(val) + sAccent.Render(" ›")
			} else {
				val = sDim.Render(val)
			}
		} else {
			f.input.Width = max(8, iw-lw-8)
			f.input.Prompt = ""
			f.input.PlaceholderStyle = sFaint
			f.input.Placeholder = f.placeholder
			f.input.EchoMode = textinput.EchoNormal
			if f.password {
				f.input.EchoMode = textinput.EchoPassword
			}
			val = f.input.View()
		}
		lines = append(lines, clip(mark+ls.Render(label)+"  "+val, iw))
		if f.err != "" {
			lines = append(lines, clip(strings.Repeat(" ", lw+4)+sErr.Render(glyphErr+" "+f.err), iw))
		}
		if on {
			fe = len(lines) - 1
		}
	}
	avail := max(3, m.h-8)
	start := 0
	if fe >= avail {
		start = fe - avail + 1
	}
	if start > fs {
		start = fs
	}
	lines = lines[start:min(len(lines), start+avail)]

	hint := ""
	if h := m.fields[m.focus].hint; h != "" {
		hint = sDim.Render("  " + h)
	}
	body := strings.Join(lines, "\n") + "\n\n" + clip(hint, iw)
	return screen(m.w, m.title, m.sub, body, hints("tab/↑↓", "move", "←→", "choose", "enter", "next/submit", "esc", "cancel"))
}

// runForm shows fields in one screen and returns their values keyed by field.key.
func runForm(title, sub string, fields []*field) (map[string]string, error) {
	for i, f := range fields {
		f.input = textinput.New()
		if i == 0 {
			f.input.Focus()
		}
	}
	m := formModel{title: title, sub: sub, fields: fields, w: 80, h: 24}
	final, err := tea.NewProgram(m, tea.WithAltScreen()).Run()
	if err != nil {
		return nil, err
	}
	fm := final.(formModel)
	if !fm.submitted {
		return nil, fmt.Errorf("cancelled")
	}
	return fm.vals(), nil
}
