package main

import (
	"fmt"
	"strings"
)

// rodarDemo: álbum fictício fixo, offline e determinístico.
func rodarDemo() string {
	a := albumDemo()
	res, err := gerar(a)
	if err != nil {
		return "erro: " + err.Error() + "\n"
	}
	var b strings.Builder
	b.WriteString("ARA 832 — Capas de Álbuns · demo (álbum fictício, offline)\n")
	fmt.Fprintf(&b, "artista: %s\nálbum:   %s\ngênero:  %s (motivo: %s)\nclima:   %s\n",
		res.Artista, res.Album, res.Genero, res.Motivo, res.Clima)
	fmt.Fprintf(&b, "paleta:  fundo %s · primária %s · secundária %s · acento %s · texto %s\n",
		res.Paleta.Fundo, res.Paleta.Primaria, res.Paleta.Secundaria, res.Paleta.Acento, res.Paleta.Texto)
	fmt.Fprintf(&b, "contraste título×fundo: %.2f:1 (AA: %v)\n", res.Contraste.TituloFundo, res.Contraste.AprovadoAA)
	fmt.Fprintf(&b, "variantes de capa 800×800: %d (%s; %s; %s)\n",
		len(res.Variantes), res.Variantes[0].Nome, res.Variantes[1].Nome, res.Variantes[2].Nome)
	bloco := func(nome string, faixas []FaixaLado, dur int) {
		fmt.Fprintf(&b, "lado %s (%s):\n", nome, formatarDuracao(dur))
		for _, f := range faixas {
			fmt.Fprintf(&b, "  %d. %-22s %s\n", f.Numero, f.Titulo, f.Duracao)
		}
	}
	bloco("A", res.LadoA, res.DuracaoLadoAS)
	bloco("B", res.LadoB, res.DuracaoLadoBS)
	fmt.Fprintf(&b, "duração total: %s (%ds) · diferença entre lados: %ds\n",
		res.DuracaoTotal, res.DuracaoTotalS, abs(res.DuracaoLadoAS-res.DuracaoLadoBS))
	b.WriteString("capa e contracapa em SVG: rode `ara832 capa exemplo/album-demo.json`\n")
	return b.String()
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
