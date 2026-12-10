package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Palette (Tokyo Night, shared with the gv TUI).
var (
	colAccent = lipgloss.Color("#7aa2f7")
	colFg     = lipgloss.Color("#c0caf5")
	colDim    = lipgloss.Color("#646d96")
	colFaint  = lipgloss.Color("#3b4261")
	colSel    = lipgloss.Color("#24283b")
	colGreen  = lipgloss.Color("#9ece6a")
	colRun    = lipgloss.Color("#56b4e9")
	colWarn   = lipgloss.Color("#e69f00")
	colRed    = lipgloss.Color("#f7768e")
)

const (
	glyphOK   = "✓"
	glyphErr  = "✕"
	glyphWarn = "▲"
	glyphCur  = "▌"
)

var (
	sBrand  = lipgloss.NewStyle().Bold(true).Foreground(colSel).Background(colAccent)
	sTitle  = lipgloss.NewStyle().Bold(true).Foreground(colFg)
	sDim    = lipgloss.NewStyle().Foreground(colDim)
	sFaint  = lipgloss.NewStyle().Foreground(colFaint)
	sAccent = lipgloss.NewStyle().Foreground(colAccent)
	sBold   = lipgloss.NewStyle().Foreground(colFg).Bold(true)
	sHit    = lipgloss.NewStyle().Foreground(colAccent).Bold(true).Underline(true)
	sErr    = lipgloss.NewStyle().Foreground(colRed)
	sWarn   = lipgloss.NewStyle().Foreground(colWarn)
	sOK     = lipgloss.NewStyle().Foreground(colGreen)
	sSelRow = lipgloss.NewStyle().Background(colSel)
	sBox    = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(colFaint).Padding(0, 1)
)

// typeColor gives each database engine a stable tag color.
func typeColor(t string) lipgloss.Color {
	switch t {
	case "postgresql", "postgres":
		return colRun
	case "mysql":
		return colWarn
	}
	return colGreen
}

func typeTag(t string) string {
	return lipgloss.NewStyle().Foreground(typeColor(t)).Render(t)
}

// hints renders footer key hints from alternating key, description pairs.
func hints(kv ...string) string {
	parts := make([]string, 0, len(kv)/2)
	for i := 0; i+1 < len(kv); i += 2 {
		parts = append(parts, sAccent.Bold(true).Render(kv[i])+" "+sDim.Render(kv[i+1]))
	}
	return strings.Join(parts, sFaint.Render("  ·  "))
}

// screen lays out header, rounded body box and footer for a terminal of w x h.
func screen(w int, title, sub, body, foot string) string {
	if w <= 0 {
		w = 80
	}
	w = max(24, min(w, 100))
	head := sBrand.Render(" dbear ") + " " + sTitle.Render(title)
	if sub != "" {
		head += "  " + sDim.Render(sub)
	}
	head = lipgloss.NewStyle().MaxWidth(w).Render(head)
	box := sBox.Width(w - 2).Render(body)
	return head + "\n\n" + box + "\n" + lipgloss.NewStyle().MaxWidth(w).Render(foot)
}

// inner is the usable text width inside screen's box.
func inner(w int) int {
	if w <= 0 {
		w = 80
	}
	return max(24, min(w, 100)) - 4
}

func clip(s string, w int) string { return lipgloss.NewStyle().MaxWidth(w).Render(s) }

func target(host string, port int, db string) string {
	t := host
	if port > 0 {
		t += ":" + itoa(port)
	}
	if db != "" {
		if t != "" {
			t += "/"
		}
		t += db
	}
	return t
}
