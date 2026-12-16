package main

import (
	"strings"
	"testing"
)

func TestPaletaDeterministica(t *testing.T) {
	a := albumDemo()
	p1, p2 := paletaDe(a, 0), paletaDe(a, 0)
	if p1 != p2 {
		t.Fatalf("paleta não determinística: %+v vs %+v", p1, p2)
	}
	outra := a
	outra.Album = "Outro Disco"
	// álbum diferente pode cair na mesma paleta por acaso de índice;
	// o que importa é a capa completa mudar (motivo/título).
	if capaSVG(a, 0) == capaSVG(outra, 0) {
		t.Fatal("capas de álbuns diferentes saíram idênticas")
	}
	if razaoContraste(p1.Texto, p1.Fundo) < 4.5 {
		t.Fatalf("contraste título×fundo baixo: %.2f", razaoContraste(p1.Texto, p1.Fundo))
	}
}

func TestMotivosPorGenero(t *testing.T) {
	esperado := map[string]string{
		"rock": "sulcos", "jazz": "ondas", "mpb": "raios",
		"eletronica": "equalizador", "classica": "grade",
		"hip-hop": "equalizador", "sertanejo": "raios", "indie": "grade",
	}
	svgs := map[string]bool{}
	for genero, trecho := range esperado {
		a := albumDemo()
		a.Genero = genero
		res, err := gerar(a)
		if err != nil {
			t.Fatalf("%s: %v", genero, err)
		}
		if !strings.Contains(res.Motivo, trecho) {
			t.Errorf("%s: motivo %q sem %q", genero, res.Motivo, trecho)
		}
		svg := res.Variantes[0].SVG
		if !strings.Contains(svg, `width="800" height="800"`) {
			t.Errorf("%s: capa não é 800x800", genero)
		}
		if svgs[svg] {
			t.Errorf("%s: capa repetida de outro gênero", genero)
		}
		svgs[svg] = true
	}
}

func TestParticaoEquilibradaECompleta(t *testing.T) {
	a := albumDemo()
	ladoA, ladoB, durA, durB := dividirLados(a.Faixas)
	if len(ladoA)+len(ladoB) != len(a.Faixas) {
		t.Fatal("partição perdeu faixa")
	}
	vistos := map[int]bool{}
	for _, f := range append(append([]FaixaLado{}, ladoA...), ladoB...) {
		if vistos[f.Numero] {
			t.Fatalf("faixa %d duplicada", f.Numero)
		}
		vistos[f.Numero] = true
	}
	total := duracaoTotal(a.Faixas)
	if durA+durB != total {
		t.Fatalf("soma dos lados %d != total %d", durA+durB, total)
	}
	// ótimo contíguo: nenhuma outra divisão difere menos
	melhor := abs(durA - durB)
	acum := 0
	for i, f := range a.Faixas {
		acum += f.DuracaoS
		if i == len(a.Faixas)-1 {
			break
		}
		if d := abs(total - 2*acum); d < melhor {
			t.Fatalf("existe divisão melhor: dif %d < %d", d, melhor)
		}
	}
	// ordem preservada e lado B não vazio
	if len(ladoB) == 0 || ladoA[len(ladoA)-1].Numero+1 != ladoB[0].Numero {
		t.Fatal("ordem/lados quebrados")
	}
}

func TestTotalEContracapa(t *testing.T) {
	res, err := gerar(albumDemo())
	if err != nil {
		t.Fatal(err)
	}
	if res.DuracaoTotalS != 1784 || res.DuracaoTotal != "29:44" {
		t.Fatalf("total errado: %ds %s", res.DuracaoTotalS, res.DuracaoTotal)
	}
	for _, f := range albumDemo().Faixas {
		if !strings.Contains(res.ContracapaSVG, f.Titulo) {
			t.Errorf("contracapa sem a faixa %q", f.Titulo)
		}
	}
	for _, trecho := range []string{"LADO A", "LADO B", "29:44"} {
		if !strings.Contains(res.ContracapaSVG, trecho) {
			t.Errorf("contracapa sem %q", trecho)
		}
	}
	if len(res.Variantes) != 3 {
		t.Fatalf("esperava 3 variantes, veio %d", len(res.Variantes))
	}
	if res.Variantes[0].SVG == res.Variantes[1].SVG || res.Variantes[1].SVG == res.Variantes[2].SVG {
		t.Fatal("variantes idênticas")
	}
}

func TestValidacoes(t *testing.T) {
	base := albumDemo()
	casos := []struct {
		nome string
		muda func(*Album)
	}{
		{"sem artista", func(a *Album) { a.Artista = " " }},
		{"sem álbum", func(a *Album) { a.Album = "" }},
		{"faixas vazias", func(a *Album) { a.Faixas = nil }},
		{"duração zero", func(a *Album) { a.Faixas[0].DuracaoS = 0 }},
		{"duração negativa", func(a *Album) { a.Faixas[1].DuracaoS = -30 }},
		{"gênero desconhecido", func(a *Album) { a.Genero = "forró" }},
		{"clima desconhecido", func(a *Album) { a.Clima = "chuvoso" }},
		{"faixa sem título", func(a *Album) { a.Faixas[2].Titulo = "" }},
	}
	for _, c := range casos {
		a := base
		a.Faixas = append([]Faixa{}, base.Faixas...)
		c.muda(&a)
		if _, err := gerar(a); err == nil {
			t.Errorf("%s: esperava erro", c.nome)
		}
	}
	// acentos/caixa são aceitos e normalizados
	a := base
	a.Genero, a.Clima = "Eletrônica", "Melancólico"
	res, err := gerar(a)
	if err != nil || res.Genero != "eletronica" || res.Clima != "melancolico" {
		t.Fatalf("normalização falhou: %+v %v", res.Genero, err)
	}
}

func TestDemoEGraficoDeterministicos(t *testing.T) {
	if rodarDemo() != rodarDemo() {
		t.Fatal("demo não determinística")
	}
	if graficoSVG() != graficoSVG() {
		t.Fatal("gráfico não determinístico")
	}
	g := graficoSVG()
	for _, trecho := range []string{"lado A", "lado B", "29:44", "ARA 832"} {
		if !strings.Contains(g, trecho) {
			t.Errorf("gráfico sem %q", trecho)
		}
	}
	if !strings.Contains(rodarDemo(), "Maré Alta") {
		t.Fatal("demo sem o álbum fictício")
	}
}

func TestUmaFaixaSo(t *testing.T) {
	a := albumDemo()
	a.Faixas = a.Faixas[:1]
	res, err := gerar(a)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.LadoA) != 1 || len(res.LadoB) != 0 {
		t.Fatalf("uma faixa: A=%d B=%d", len(res.LadoA), len(res.LadoB))
	}
}
