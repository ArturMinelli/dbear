package ui

import (
	"dbear/internal/config"
	"fmt"
	"strings"
)

func DisplayConnectionsList(connections []config.Connection) error {
	if len(connections) == 0 {
		fmt.Println(sBrand.Render(" dbear ") + "  " + sDim.Render("No connections yet. Add one with `dbear connections add` or `dbear import`."))
		return nil
	}

	w := [3]int{len("NAME"), len("TYPE"), len("HOST")}
	hosts := make([]string, len(connections))
	for i, c := range connections {
		hosts[i] = c.Host
		if c.Port > 0 {
			hosts[i] += fmt.Sprintf(":%d", c.Port)
		}
		w[0], w[1], w[2] = max(w[0], len(c.Name)), max(w[1], len(c.Type)), max(w[2], len(hosts[i]))
	}
	cell := func(s string, n int) string { return s + strings.Repeat(" ", n-len(s)) }

	var b strings.Builder
	b.WriteString(sDim.Bold(true).Render(cell("NAME", w[0]) + "  " + cell("TYPE", w[1]) + "  " + cell("HOST", w[2]) + "  DATABASE"))
	for i, c := range connections {
		b.WriteString("\n" + sBold.Render(cell(c.Name, w[0])) + "  " + typeTag(c.Type) + strings.Repeat(" ", w[1]-len(c.Type)) +
			"  " + sDim.Render(cell(hosts[i], w[2])) + "  " + sAccent.Render(c.Database))
	}
	fmt.Println(sBrand.Render(" dbear ") + " " + sTitle.Render("Connections") + "  " + sDim.Render(fmt.Sprintf("%d saved", len(connections))))
	fmt.Println()
	fmt.Println(sBox.Render(b.String()))
	return nil
}
