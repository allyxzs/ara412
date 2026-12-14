package main

import (
	"fmt"
	"html"
	"strings"
)

// GraficoSVG desenha a pauta da demo: cinco linhas de partitura, uma
// nota por semana (altura = commits), barras de churn ao fundo e os
// números-âncora. Saída determinística, conferida byte a byte no CI.
func GraficoSVG(r Report) string {
	const (
		w, h    = 820, 460
		left    = 70
		right   = 790
		staffY  = 150 // primeira linha da pauta
		lineGap = 22
	)
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+"\n", w, h, w, h)
	b.WriteString(`<rect width="820" height="460" fill="#f7f1e3"/>` + "\n")
	b.WriteString(`<rect x="14" y="14" width="792" height="432" fill="none" stroke="#8a6d3b" stroke-width="2"/>` + "\n")
	fmt.Fprintf(&b, `<text x="410" y="52" text-anchor="middle" font-family="Georgia,serif" font-size="30" fill="#2e2418">ARA 412 — Ritmo</text>`+"\n")
	fmt.Fprintf(&b, `<text x="410" y="80" text-anchor="middle" font-family="Georgia,serif" font-size="16" font-style="italic" fill="#6b5732">batidas por semana · demo sintética determinística</text>`+"\n")

	maxCommits, maxChurn := 1, 1
	for _, wk := range r.Weeks {
		if wk.Commits > maxCommits {
			maxCommits = wk.Commits
		}
		if wk.Churn > maxChurn {
			maxChurn = wk.Churn
		}
	}
	n := len(r.Weeks)
	step := float64(right-left) / float64(maxInt(n, 1))

	// Barras de churn atrás da pauta.
	for i, wk := range r.Weeks {
		x := float64(left) + step*float64(i) + step*0.22
		bh := 150 * float64(wk.Churn) / float64(maxChurn)
		fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="#d9c49a" opacity="0.65"/>`+"\n",
			x, float64(staffY+4*lineGap+46)-bh, step*0.56, bh)
	}
	// Cinco linhas da pauta.
	for i := 0; i < 5; i++ {
		y := staffY + i*lineGap
		fmt.Fprintf(&b, `<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="#4a3a22" stroke-width="1.4"/>`+"\n", left-24, y, right+6, y)
	}
	// Clave estilizada e compasso.
	b.WriteString(`<text x="52" y="252" font-family="Georgia,serif" font-size="86" fill="#2e2418">𝄞</text>` + "\n")
	b.WriteString(`<text x="104" y="196" font-family="Georgia,serif" font-size="30" font-weight="bold" fill="#2e2418">4</text>` + "\n")
	b.WriteString(`<text x="104" y="232" font-family="Georgia,serif" font-size="30" font-weight="bold" fill="#2e2418">4</text>` + "\n")

	// Uma nota por semana: altura na pauta ∝ commits; haste e bandeira.
	for i, wk := range r.Weeks {
		x := float64(left) + step*float64(i) + step/2 + 18
		frac := float64(wk.Commits) / float64(maxCommits)
		y := float64(staffY+4*lineGap) - frac*float64(4*lineGap+44)
		color := "#7a3b1e"
		if wk.Commits <= 2 {
			color = "#a08b5f" // semana de silêncio, nota apagada
		}
		fmt.Fprintf(&b, `<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="%s" stroke-width="2.4"/>`+"\n", x+9, y, x+9, y-42, color)
		fmt.Fprintf(&b, `<path d="M %.1f %.1f q 14 4 12 18 q -2 -10 -12 -12 z" fill="%s"/>`+"\n", x+9, y-42, color)
		fmt.Fprintf(&b, `<ellipse cx="%.1f" cy="%.1f" rx="10" ry="7" fill="%s" transform="rotate(-18 %.1f %.1f)"/>`+"\n", x, y, color, x, y)
		fmt.Fprintf(&b, `<text x="%.1f" y="%d" text-anchor="middle" font-family="Georgia,serif" font-size="13" font-weight="bold" fill="#2e2418">%d</text>`+"\n", x, staffY+4*lineGap+64, wk.Commits)
		fmt.Fprintf(&b, `<text x="%.1f" y="%d" text-anchor="middle" font-family="monospace" font-size="9.5" fill="#6b5732">%s</text>`+"\n", x, staffY+4*lineGap+80, html.EscapeString(strings.TrimPrefix(wk.Week, "2026-")))
	}
	// Barra final dupla.
	fmt.Fprintf(&b, `<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="#4a3a22" stroke-width="1.6"/>`+"\n", right+2, staffY, right+2, staffY+4*lineGap)
	fmt.Fprintf(&b, `<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="#4a3a22" stroke-width="5"/>`+"\n", right+9, staffY, right+9, staffY+4*lineGap)

	fmt.Fprintf(&b, `<text x="410" y="402" text-anchor="middle" font-family="Georgia,serif" font-size="17" fill="#2e2418">%d commits · %d merges (%.1f%%) · higiene %.2f/100 (nota %s) · pico às %02dh de %s</text>`+"\n",
		r.Total, r.Merges, r.MergePct, r.Hygiene.Score, r.Hygiene.Grade, r.Cadence.PeakHour, r.Cadence.PeakWeekday)
	hot := ""
	if len(r.HotFiles) > 0 {
		hot = fmt.Sprintf("arquivo mais quente: %s (%d toques) · ", r.HotFiles[0].Path, r.HotFiles[0].Touches)
	}
	fmt.Fprintf(&b, `<text x="410" y="428" text-anchor="middle" font-family="Georgia,serif" font-size="14" font-style="italic" fill="#6b5732">%s%.2f commits/semana · %s</text>`+"\n",
		html.EscapeString(hot), r.Cadence.CommitsPerWeek, html.EscapeString(r.Verdict))
	b.WriteString("</svg>\n")
	return b.String()
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
