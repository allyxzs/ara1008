package main

import (
	"fmt"
	"strings"
)

// GraficoSVG renders the demo risk matrix as a deterministic SVG bar chart.
func GraficoSVG() string {
	rows := AssessAll(DemoFragments())
	labels := []string{"Fire", "Drought", "Pests", "Deforestation"}
	colors := []string{"#fb923c", "#facc15", "#a3e635", "#f87171"}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 880 460" font-family="sans-serif">` + "\n")
	b.WriteString(`<rect width="880" height="460" fill="#0d1117"/>` + "\n")
	b.WriteString(`<text x="40" y="44" font-size="24" font-weight="bold" fill="#f3f4f6">ARA 1008 — Forest risk by fragment</text>` + "\n")
	for j, l := range labels {
		x := 300 + j*140
		fmt.Fprintf(&b, `<rect x="%d" y="60" width="14" height="14" rx="3" fill="%s"/><text x="%d" y="72" font-size="14" fill="#cbd5e1">%s</text>`+"\n", x, colors[j], x+20, l)
	}
	for i, a := range rows {
		y := 110 + i*82
		vals := []float64{a.Risks.Fire, a.Risks.Drought, a.Risks.Pests, a.Risks.Deforestation}
		fmt.Fprintf(&b, `<text x="40" y="%d" font-size="16" fill="#f3f4f6">%s</text>`+"\n", y+16, a.Name)
		fmt.Fprintf(&b, `<text x="40" y="%d" font-size="13" fill="#94a3b8">overall %.1f · %s</text>`+"\n", y+38, a.Overall, a.Level)
		for j, v := range vals {
			x := 300 + j*140
			h := v * 0.55
			fmt.Fprintf(&b, `<rect x="%d" y="%.1f" width="52" height="%.1f" rx="6" fill="%s"/>`+"\n", x, float64(y+58)-h, h, colors[j])
			fmt.Fprintf(&b, `<text x="%d" y="%d" font-size="13" fill="#e5e7eb">%.0f</text>`+"\n", x+8, y+76, v)
		}
	}
	b.WriteString("</svg>\n")
	return b.String()
}
