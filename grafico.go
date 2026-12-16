package main

import (
	"fmt"
	"strings"
)

// graficoSVG: barras das durações por faixa da demo, coloridas por lado
// A/B, gerado pelo próprio código e determinístico byte a byte.
func graficoSVG() string {
	a := albumDemo()
	res, _ := gerar(a)
	lado := map[int]string{}
	for _, f := range res.LadoA {
		lado[f.Numero] = "A"
	}
	for _, f := range res.LadoB {
		lado[f.Numero] = "B"
	}
	maxD := 1
	for _, f := range a.Faixas {
		if f.DuracaoS > maxD {
			maxD = f.DuracaoS
		}
	}

	const largura, topo, base = 900, 150, 470
	altura := base + 110
	n := len(a.Faixas)
	passo := float64(largura-140) / float64(n)
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img" aria-label="Durações das faixas do álbum demo do ARA 832">`+"\n", largura, altura, largura, altura)
	fmt.Fprintf(&b, "  <rect width=\"%d\" height=\"%d\" fill=\"#2b1d12\"/>\n", largura, altura)
	b.WriteString("  <text x=\"44\" y=\"52\" font-family=\"Georgia, serif\" font-size=\"30\" font-weight=\"bold\" fill=\"#f7e8c9\">ARA 832 · Capas de Álbuns</text>\n")
	fmt.Fprintf(&b, "  <text x=\"44\" y=\"84\" font-family=\"Georgia, serif\" font-size=\"17\" fill=\"#d9c39a\">%s — %s · duração total %s (%ds) · lado A %s · lado B %s</text>\n",
		esc(a.Artista), esc(a.Album), res.DuracaoTotal, res.DuracaoTotalS, formatarDuracao(res.DuracaoLadoAS), formatarDuracao(res.DuracaoLadoBS))
	fmt.Fprintf(&b, "  <rect x=\"44\" y=\"104\" width=\"18\" height=\"18\" fill=\"%s\"/><text x=\"70\" y=\"119\" font-family=\"monospace\" font-size=\"14\" fill=\"#f7e8c9\">lado A</text>\n", res.Paleta.Primaria)
	fmt.Fprintf(&b, "  <rect x=\"150\" y=\"104\" width=\"18\" height=\"18\" fill=\"%s\"/><text x=\"176\" y=\"119\" font-family=\"monospace\" font-size=\"14\" fill=\"#f7e8c9\">lado B</text>\n", res.Paleta.Secundaria)
	for i := 0; i <= 4; i++ {
		y := float64(base) - float64(base-topo)*float64(i)/4
		fmt.Fprintf(&b, "  <line x1=\"70\" y1=\"%.1f\" x2=\"%d\" y2=\"%.1f\" stroke=\"#5a4028\" stroke-width=\"1\"/>\n", y, largura-50, y)
		fmt.Fprintf(&b, "  <text x=\"62\" y=\"%.1f\" text-anchor=\"end\" font-family=\"monospace\" font-size=\"12\" fill=\"#d9c39a\">%s</text>\n", y+4, formatarDuracao(maxD*i/4))
	}
	for i, f := range a.Faixas {
		x := 80 + float64(i)*passo
		alt := float64(base-topo) * float64(f.DuracaoS) / float64(maxD)
		cor := res.Paleta.Primaria
		if lado[i+1] == "B" {
			cor = res.Paleta.Secundaria
		}
		fmt.Fprintf(&b, "  <rect x=\"%.1f\" y=\"%.1f\" width=\"%.1f\" height=\"%.1f\" rx=\"6\" fill=\"%s\"/>\n", x, float64(base)-alt, passo-16, alt, cor)
		fmt.Fprintf(&b, "  <text x=\"%.1f\" y=\"%.1f\" text-anchor=\"middle\" font-family=\"monospace\" font-size=\"13\" fill=\"#f7e8c9\">%s</text>\n", x+(passo-16)/2, float64(base)-alt-8, formatarDuracao(f.DuracaoS))
		fmt.Fprintf(&b, "  <text x=\"%.1f\" y=\"%d\" text-anchor=\"middle\" font-family=\"monospace\" font-size=\"13\" fill=\"#d9c39a\">%d·%s</text>\n", x+(passo-16)/2, base+24, i+1, lado[i+1])
		titulo := f.Titulo
		if len([]rune(titulo)) > 16 {
			titulo = string([]rune(titulo)[:15]) + "…"
		}
		fmt.Fprintf(&b, "  <text x=\"%.1f\" y=\"%d\" text-anchor=\"end\" transform=\"rotate(-28 %.1f %d)\" font-family=\"Georgia, serif\" font-size=\"13\" fill=\"#f7e8c9\">%s</text>\n",
			x+(passo-16)/2, base+44, x+(passo-16)/2, base+44, esc(titulo))
	}
	b.WriteString("</svg>\n")
	return b.String()
}
