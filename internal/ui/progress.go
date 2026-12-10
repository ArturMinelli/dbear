package ui

import (
	"fmt"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
)

type progressTask func() (interface{}, error)

type progressDoneMsg struct {
	value interface{}
	err   error
}

type progressModel struct {
	spinner  spinner.Model
	message  string
	task     progressTask
	start    time.Time
	w        int
	value    interface{}
	err      error
	quitting bool
}

func newProgressModel(message string, task progressTask) progressModel {
	spin := spinner.New()
	spin.Spinner = spinner.MiniDot
	spin.Style = sAccent
	return progressModel{spinner: spin, message: message, task: task, start: time.Now()}
}

func (m progressModel) Init() tea.Cmd {
	return tea.Batch(m.spinner.Tick, func() tea.Msg {
		value, err := m.task()
		return progressDoneMsg{value: value, err: err}
	})
}

func (m progressModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case progressDoneMsg:
		m.value, m.err, m.quitting = msg.value, msg.err, true
		return m, tea.Quit
	case tea.WindowSizeMsg:
		m.w = msg.Width
	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			m.err, m.quitting = fmt.Errorf("cancelled"), true
			return m, tea.Quit
		}
	}
	var cmd tea.Cmd
	m.spinner, cmd = m.spinner.Update(msg)
	return m, cmd
}

func (m progressModel) View() string {
	if m.quitting {
		return ""
	}
	el := time.Since(m.start).Round(time.Second)
	body := m.spinner.View() + " " + sBold.Render(m.message) + "  " + sDim.Render(el.String())
	return "\n" + screen(m.w, "Working", "", body, hints("ctrl+c", "cancel")) + "\n"
}

func RunWithSpinner(message string, task progressTask) (interface{}, error) {
	final, err := tea.NewProgram(newProgressModel(message, task)).Run()
	if err != nil {
		return nil, err
	}
	model := final.(progressModel)
	return model.value, model.err
}
