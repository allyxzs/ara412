package main

import (
	"fmt"
	"html"
	"strings"
)

// clefPath é a clave de sol desenhada à mão em traço único (caixa
// 64×150; a pauta ocupa y=34..106 e a espiral abraça a linha do sol).
// A mesma clave aparece na interface web.
const clefPath = "M30 132 C18 146 4 140 8 126 C11 115 24 114 29 124 C33 104 35 74 37 46 " +
	"C38 30 39 16 34 9 C29 2 19 7 21 18 C23 30 34 38 40 52 C48 70 52 86 44 98 " +
	"C35 111 16 108 13 93 C10 78 24 69 36 76 C46 82 45 96 35 99"

// GraficoSVG desenha a folha de partitura da demo: papel creme sobre
// madeira escura, metrônomo piramidal no canto e dois sistemas de
// pauta com um compasso por semana (altura da nota = commits,
// apojatura = merges, cunha = churn). Saída determinística,
// conferida byte a byte no CI.
func GraficoSVG(r Report) string {
	const (
		w, h   = 820, 460
		sheetX = 18
		sheetY = 14
		sheetW = 784
		sheetH = 432
		startX = 128 // primeiro compasso, depois da clave e do 4/4
		endX   = 786
		gap    = 13 // distância entre linhas da pauta
	)
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+"\n", w, h, w, h)
	b.WriteString("<title>ARA 412 — Ritmo: folha de partitura da demo, clave de sol 𝄞 desenhada à mão</title>\n")
	// Tampo de madeira e folha creme levemente girada.
	b.WriteString(`<rect width="820" height="460" fill="#241509"/>` + "\n")
	for x := 0; x < w; x += 118 {
		fmt.Fprintf(&b, `<rect x="%d" width="3" height="460" fill="#1a0e05"/>`+"\n", x)
	}
	fmt.Fprintf(&b, `<g transform="rotate(-0.4 410 230)"><rect x="%d" y="%d" width="%d" height="%d" fill="#f6eed8"/>`+"\n",
		sheetX, sheetY, sheetW, sheetH)
	// Pautas impressas ao fundo da folha.
	for base := sheetY + 96; base < sheetY+sheetH-30; base += 96 {
		for i := 0; i < 5; i++ {
			y := base + i*11
			fmt.Fprintf(&b, `<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="#d8c9a3" stroke-width="1"/>`+"\n",
				sheetX+16, y, sheetX+sheetW-16, y)
		}
	}
	// Cabeçalho de edição impressa.
	b.WriteString(`<text x="44" y="42" font-family="Georgia,serif" font-size="11" letter-spacing="3" fill="#5d4a2c">ARA 412</text>` + "\n")
	b.WriteString(`<text x="356" y="44" text-anchor="middle" font-family="Georgia,serif" font-size="12" letter-spacing="4" fill="#5d4a2c">OP. 412 · PARA REPOSITÓRIO E GIT LOG</text>` + "\n")
	b.WriteString(`<text x="356" y="96" text-anchor="middle" font-family="Georgia,serif" font-size="54" font-weight="bold" letter-spacing="7" fill="#2b2118">RITMO</text>` + "\n")
	b.WriteString(`<text x="356" y="122" text-anchor="middle" font-family="Georgia,serif" font-size="16" font-style="italic" fill="#7a3b1e">O histórico, no compasso.</text>` + "\n")

	maxCommits, maxChurn := 1, 1
	peak := WeekBeat{}
	for _, wk := range r.Weeks {
		if wk.Commits > maxCommits {
			maxCommits = wk.Commits
		}
		if wk.Churn > maxChurn {
			maxChurn = wk.Churn
		}
		if wk.Commits > peak.Commits {
			peak = wk
		}
	}
	bpm := peak.Commits * 7
	if bpm < 50 {
		bpm = 50
	}
	if bpm > 140 {
		bpm = 140
	}
	fmt.Fprintf(&b, `<text x="44" y="146" font-family="Georgia,serif" font-size="15" font-style="italic" font-weight="bold" fill="#2b2118">Allegro moderato (♩ = %d)</text>`+"\n", bpm)
	fmt.Fprintf(&b, `<text x="648" y="146" text-anchor="end" font-family="Georgia,serif" font-size="12.5" font-style="italic" fill="#5d4a2c">semana de pico: %d commits (%s)</text>`+"\n",
		peak.Commits, html.EscapeString(peak.Week))

	// Dois sistemas de oito compassos.
	mw := float64(endX-startX) / 8
	for sys := 0; sys < 2; sys++ {
		top := 176 + sys*118
		bottom := top + 4*gap
		for i := 0; i < 5; i++ {
			y := top + i*gap
			fmt.Fprintf(&b, `<line x1="34" y1="%d" x2="%d" y2="%d" stroke="#4a3a22" stroke-width="1.4"/>`+"\n", y, endX, y)
		}
		scale := float64(4*gap) / 72
		fmt.Fprintf(&b, `<g transform="translate(38 %.1f) scale(%.3f)"><path d="%s" fill="none" stroke="#2b2118" stroke-width="3.4" stroke-linecap="round"/></g>`+"\n",
			float64(top)-34*scale, scale, clefPath)
		fmt.Fprintf(&b, `<text x="92" y="%d" font-family="Georgia,serif" font-size="23" font-weight="bold" fill="#2b2118">4</text>`+"\n", top+23)
		fmt.Fprintf(&b, `<text x="92" y="%d" font-family="Georgia,serif" font-size="23" font-weight="bold" fill="#2b2118">4</text>`+"\n", top+49)
		for i := 0; i < 8; i++ {
			idx := sys*8 + i
			if idx >= len(r.Weeks) {
				break
			}
			wk := r.Weeks[idx]
			x0 := float64(startX) + mw*float64(i)
			cx := x0 + mw/2 + 7
			frac := float64(wk.Commits) / float64(maxCommits)
			y := float64(bottom) - frac*float64(4*gap+20)
			color := "#7a3b1e"
			if wk.Commits <= 2 {
				color = "#a08b5f" // semana de silêncio, nota apagada
			}
			fmt.Fprintf(&b, `<line x1="%.1f" y1="%d" x2="%.1f" y2="%d" stroke="#4a3a22" stroke-width="1.6"/>`+"\n", x0, top, x0, bottom)
			fmt.Fprintf(&b, `<text x="%.1f" y="%d" font-family="Georgia,serif" font-size="11" font-style="italic" fill="#5d4a2c">%s</text>`+"\n",
				x0+4, top-12, html.EscapeString(strings.TrimPrefix(wk.Week, "2026-")))
			for ly := float64(top - 2*gap); ly >= y-4; ly -= 2 * gap {
				fmt.Fprintf(&b, `<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#4a3a22" stroke-width="1.4"/>`+"\n", cx-15, ly, cx+15, ly)
			}
			if wk.Merges > 0 { // apojatura dos merges
				gx, gy := cx-23, y+14
				if gy > float64(bottom-5) {
					gy = float64(bottom - 5)
				}
				fmt.Fprintf(&b, `<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#5d4a2c" stroke-width="1.7"/>`+"\n", gx+5.5, gy, gx+5.5, gy-21)
				fmt.Fprintf(&b, `<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#5d4a2c" stroke-width="1.7"/>`+"\n", gx+1, gy-5, gx+10, gy-16)
				fmt.Fprintf(&b, `<ellipse cx="%.1f" cy="%.1f" rx="6" ry="4.2" fill="#5d4a2c" transform="rotate(-18 %.1f %.1f)"/>`+"\n", gx, gy, gx, gy)
			}
			up := y >= float64(top+2*gap)
			sx, sy := cx+9, y-38
			if !up {
				sx, sy = cx-9, y+38
			}
			fmt.Fprintf(&b, `<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="%s" stroke-width="2.4"/>`+"\n", sx, y, sx, sy, color)
			if up {
				fmt.Fprintf(&b, `<path d="M %.1f %.1f q 13 4 11 16 q -2 -9 -11 -11 z" fill="%s"/>`+"\n", sx, sy, color)
			} else {
				fmt.Fprintf(&b, `<path d="M %.1f %.1f q -13 -4 -11 -16 q 2 9 11 11 z" fill="%s"/>`+"\n", sx, sy, color)
			}
			fmt.Fprintf(&b, `<ellipse cx="%.1f" cy="%.1f" rx="9.5" ry="6.7" fill="%s" transform="rotate(-18 %.1f %.1f)"/>`+"\n", cx, y, color, cx, y)
			labelY, labelX := y-16, cx
			if up {
				labelX = cx - 6
			}
			if y < float64(top+2) { // nota acima da pauta: número ao lado
				labelX, labelY = cx+22, y+5
			}
			fmt.Fprintf(&b, `<text x="%.1f" y="%.1f" text-anchor="middle" font-family="Georgia,serif" font-size="13" font-weight="bold" fill="#2b2118">%d</text>`+"\n", labelX, labelY, wk.Commits)
			fmt.Fprintf(&b, `<text x="%.1f" y="%d" text-anchor="middle" font-family="Georgia,serif" font-size="14.5" font-style="italic" font-weight="bold" fill="#7a3b1e">%s</text>`+"\n",
				cx, bottom+23, dynamicsLabel(wk.Commits, maxCommits))
			hw := (mw - 22) * float64(wk.Churn) / float64(maxChurn)
			if hw < 4 {
				hw = 4
			}
			fmt.Fprintf(&b, `<path d="M %.1f %d L %.1f %d M %.1f %d L %.1f %d" stroke="#5d4a2c" stroke-width="1.3" fill="none"/>`+"\n",
				cx-hw/2, bottom+36, cx+hw/2, bottom+31, cx-hw/2, bottom+36, cx+hw/2, bottom+41)
		}
		if sys == 1 { // barra final dupla
			fmt.Fprintf(&b, `<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="#4a3a22" stroke-width="1.6"/>`+"\n", endX-8, top, endX-8, bottom)
			fmt.Fprintf(&b, `<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="#2b2118" stroke-width="6"/>`+"\n", endX, top, endX, bottom)
		}
	}

	fmt.Fprintf(&b, `<text x="410" y="414" text-anchor="middle" font-family="Georgia,serif" font-size="16" fill="#2b2118">%d commits · %d merges (%.1f%%) · higiene %.2f/100 (nota %s) · pico às %02dh de %s</text>`+"\n",
		r.Total, r.Merges, r.MergePct, r.Hygiene.Score, r.Hygiene.Grade, r.Cadence.PeakHour, r.Cadence.PeakWeekday)
	hot := ""
	if len(r.HotFiles) > 0 {
		hot = fmt.Sprintf("arquivo mais quente: %s (%d toques) · ", r.HotFiles[0].Path, r.HotFiles[0].Touches)
	}
	fmt.Fprintf(&b, `<text x="410" y="438" text-anchor="middle" font-family="Georgia,serif" font-size="13.5" font-style="italic" fill="#5d4a2c">%s%.2f commits/semana · %s</text>`+"\n",
		html.EscapeString(hot), r.Cadence.CommitsPerWeek, html.EscapeString(r.Verdict))
	b.WriteString("</g>\n")

	// Metrônomo piramidal sobreposto ao canto superior direito da folha.
	b.WriteString(`<g transform="rotate(1.5 724 92)">` + "\n")
	b.WriteString(`<polygon points="700,10 748,10 780,138 668,138" fill="#6e4423" stroke="#33200e" stroke-width="2.5"/>` + "\n")
	b.WriteString(`<polygon points="700,10 724,10 724,138 668,138" fill="#8a5a33" opacity="0.55"/>` + "\n")
	b.WriteString(`<rect x="662" y="138" width="124" height="9" rx="2" fill="#3c2612"/>` + "\n")
	b.WriteString(`<polygon points="712,22 736,22 744,126 704,126" fill="#f3e8cf" stroke="#33200e" stroke-width="1.6"/>` + "\n")
	for i, label := range []string{"40", "60", "84", "108", "132"} {
		y := 40 + i*20
		fmt.Fprintf(&b, `<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="#5d4a2c" stroke-width="1.3"/>`+"\n", 714-i, y, 734+i, y)
		fmt.Fprintf(&b, `<text x="724" y="%d" text-anchor="middle" font-family="Georgia,serif" font-size="9.5" fill="#5d4a2c">%s</text>`+"\n", y-4, label)
	}
	// Haste inclinada, peso dourado e pivô.
	b.WriteString(`<line x1="724" y1="126" x2="750" y2="34" stroke="#2b2118" stroke-width="3.2"/>` + "\n")
	b.WriteString(`<rect x="736" y="44" width="26" height="16" fill="#c9a227" stroke="#33200e" stroke-width="1.6" transform="rotate(16 749 52)"/>` + "\n")
	b.WriteString(`<circle cx="724" cy="126" r="5.5" fill="#2b2118"/><circle cx="724" cy="126" r="2.2" fill="#c9a227"/>` + "\n")
	b.WriteString("</g>\n</svg>\n")
	return b.String()
}

// dynamicsLabel traduz a força da semana para dinâmica musical.
func dynamicsLabel(commits, maxCommits int) string {
	if maxCommits <= 0 {
		return "pp"
	}
	switch f := float64(commits) / float64(maxCommits); {
	case f <= 0.12:
		return "pp"
	case f <= 0.35:
		return "p"
	case f <= 0.6:
		return "mf"
	case f <= 0.85:
		return "f"
	default:
		return "ff"
	}
}
