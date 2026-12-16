package main

import (
	"fmt"
	"hash/fnv"
	"html"
	"math"
	"sort"
	"strings"
)

// Núcleo do ARA 832 — Capas de Álbuns.
// Arte procedural determinística: mesma entrada, mesma capa, byte a byte.

type Faixa struct {
	Titulo   string `json:"titulo"`
	DuracaoS int    `json:"duracao_s"`
}

type Album struct {
	Artista string  `json:"artista"`
	Album   string  `json:"album"`
	Genero  string  `json:"genero"`
	Clima   string  `json:"clima"`
	Faixas  []Faixa `json:"faixas"`
}

type Paleta struct {
	Fundo      string `json:"fundo"`
	Primaria   string `json:"primaria"`
	Secundaria string `json:"secundaria"`
	Acento     string `json:"acento"`
	Texto      string `json:"texto"`
}

type FaixaLado struct {
	Numero   int    `json:"numero"`
	Titulo   string `json:"titulo"`
	DuracaoS int    `json:"duracao_s"`
	Duracao  string `json:"duracao"`
}

type Variante struct {
	Nome string `json:"nome"`
	SVG  string `json:"svg"`
}

type Contraste struct {
	TituloFundo float64 `json:"titulo_fundo"`
	AprovadoAA  bool    `json:"aprovado_aa"`
	Texto       string  `json:"texto"`
	Fundo       string  `json:"fundo"`
}

type Resultado struct {
	Artista       string      `json:"artista"`
	Album         string      `json:"album"`
	Genero        string      `json:"genero"`
	Clima         string      `json:"clima"`
	Motivo        string      `json:"motivo"`
	Paleta        Paleta      `json:"paleta"`
	Variantes     []Variante  `json:"variantes"`
	ContracapaSVG string      `json:"contracapa_svg"`
	LadoA         []FaixaLado `json:"lado_a"`
	LadoB         []FaixaLado `json:"lado_b"`
	DuracaoLadoAS int         `json:"duracao_lado_a_s"`
	DuracaoLadoBS int         `json:"duracao_lado_b_s"`
	DuracaoTotalS int         `json:"duracao_total_s"`
	DuracaoTotal  string      `json:"duracao_total"`
	Contraste     Contraste   `json:"contraste"`
}

var generosValidos = map[string]string{
	"rock":       "sulcos de vinil e raios",
	"jazz":       "ondas sonoras",
	"mpb":        "raios de sol",
	"eletronica": "barras de equalizador",
	"classica":   "grade geométrica",
	"hip-hop":    "barras de equalizador e grade",
	"sertanejo":  "raios de sol e ondas",
	"indie":      "grade geométrica e sulcos",
}

var climasValidos = map[string]bool{
	"ensolarado": true, "noturno": true, "melancolico": true,
	"festivo": true, "minimalista": true,
}

// paletasBase por clima: {fundo, primaria, secundaria, acento}
var paletasBase = map[string][][4]string{
	"ensolarado": {
		{"#f7c948", "#d64533", "#1d7874", "#fff3d6"},
		{"#fde68a", "#b45309", "#0f766e", "#7c2d12"},
		{"#fef3c7", "#ea580c", "#0369a1", "#164e63"},
		{"#fbbf24", "#9a3412", "#166534", "#fefce8"},
	},
	"noturno": {
		{"#111827", "#f59e0b", "#38bdf8", "#e5e7eb"},
		{"#1e1b2e", "#e879a0", "#7dd3fc", "#f5f0e6"},
		{"#0f2027", "#f4d35e", "#ee964b", "#faf0ca"},
		{"#191919", "#c9a227", "#8a3324", "#f2ead8"},
	},
	"melancolico": {
		{"#334155", "#94a3b8", "#cbd5e1", "#f1f5f9"},
		{"#3f3d56", "#a8a29e", "#d6d3d1", "#f5f5f4"},
		{"#2f3e46", "#84a98c", "#cad2c5", "#f4f7f4"},
		{"#44403c", "#a8a29e", "#e7e5e4", "#fafaf9"},
	},
	"festivo": {
		{"#7c1d3f", "#ffb703", "#06d6a0", "#fff8e7"},
		{"#0b5345", "#f9c74f", "#f3722c", "#fefae0"},
		{"#5f0f40", "#fb8b24", "#9a031e", "#fff3e2"},
		{"#123524", "#e9c46a", "#e76f51", "#fefae0"},
	},
	"minimalista": {
		{"#f5f0e6", "#1c1917", "#a8a29e", "#b45309"},
		{"#ffffff", "#111111", "#d4d4d4", "#c2410c"},
		{"#ece7dd", "#2b2b2b", "#b8b0a0", "#31572c"},
		{"#f4f4f5", "#18181b", "#a1a1aa", "#0f766e"},
	},
}

func normalizar(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	r := strings.NewReplacer("á", "a", "à", "a", "â", "a", "ã", "a", "é", "e", "ê", "e", "í", "i", "ó", "o", "ô", "o", "õ", "o", "ú", "u", "ç", "c", " ", "-", "_", "-")
	return r.Replace(s)
}

func validar(a Album) (Album, error) {
	a.Artista = strings.TrimSpace(a.Artista)
	a.Album = strings.TrimSpace(a.Album)
	if a.Artista == "" {
		return a, fmt.Errorf("artista é obrigatório")
	}
	if a.Album == "" {
		return a, fmt.Errorf("album é obrigatório")
	}
	a.Genero = normalizar(a.Genero)
	if _, ok := generosValidos[a.Genero]; !ok {
		nomes := make([]string, 0, len(generosValidos))
		for g := range generosValidos {
			nomes = append(nomes, g)
		}
		sort.Strings(nomes)
		return a, fmt.Errorf("gênero desconhecido %q (válidos: %s)", a.Genero, strings.Join(nomes, ", "))
	}
	if strings.TrimSpace(a.Clima) == "" {
		a.Clima = "ensolarado"
	}
	a.Clima = normalizar(a.Clima)
	if !climasValidos[a.Clima] {
		return a, fmt.Errorf("clima desconhecido %q (válidos: ensolarado, noturno, melancolico, festivo, minimalista)", a.Clima)
	}
	if len(a.Faixas) == 0 {
		return a, fmt.Errorf("faixas vazias: informe ao menos uma faixa")
	}
	if len(a.Faixas) > 40 {
		return a, fmt.Errorf("faixas demais: máximo de 40 por álbum")
	}
	for i, f := range a.Faixas {
		if strings.TrimSpace(f.Titulo) == "" {
			return a, fmt.Errorf("faixa %d sem título", i+1)
		}
		if f.DuracaoS <= 0 || f.DuracaoS > 3600 {
			return a, fmt.Errorf("duração inválida na faixa %d (%q): %ds (use 1..3600)", i+1, f.Titulo, f.DuracaoS)
		}
		a.Faixas[i].Titulo = strings.TrimSpace(f.Titulo)
	}
	return a, nil
}

func semente(a Album) uint64 {
	h := fnv.New64a()
	_, _ = h.Write([]byte(strings.ToLower(a.Artista) + "|" + strings.ToLower(a.Album) + "|" + a.Genero + "|" + a.Clima))
	return h.Sum64()
}

func hexRGB(hex string) (int, int, int) {
	var r, g, b int
	_, _ = fmt.Sscanf(hex, "#%02x%02x%02x", &r, &g, &b)
	return r, g, b
}

func luminancia(hex string) float64 {
	r, g, b := hexRGB(hex)
	canal := func(v int) float64 {
		c := float64(v) / 255
		if c <= 0.03928 {
			return c / 12.92
		}
		return math.Pow((c+0.055)/1.055, 2.4)
	}
	return 0.2126*canal(r) + 0.7152*canal(g) + 0.0722*canal(b)
}

func razaoContraste(a, b string) float64 {
	la, lb := luminancia(a), luminancia(b)
	if la < lb {
		la, lb = lb, la
	}
	return math.Round(((la+0.05)/(lb+0.05))*100) / 100
}

func paletaDe(a Album, variante int) Paleta {
	opcoes := paletasBase[a.Clima]
	base := opcoes[int((semente(a)+uint64(variante))%uint64(len(opcoes)))]
	p := Paleta{Fundo: base[0], Primaria: base[1], Secundaria: base[2], Acento: base[3]}
	// texto = preto ou branco, o de maior contraste com o fundo
	if razaoContraste("#111111", p.Fundo) >= razaoContraste("#ffffff", p.Fundo) {
		p.Texto = "#111111"
	} else {
		p.Texto = "#ffffff"
	}
	return p
}

func formatarDuracao(seg int) string {
	if seg >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", seg/3600, (seg%3600)/60, seg%60)
	}
	return fmt.Sprintf("%d:%02d", seg/60, seg%60)
}

func duracaoTotal(faixas []Faixa) int {
	t := 0
	for _, f := range faixas {
		t += f.DuracaoS
	}
	return t
}

// dividirLados escolhe o ponto de corte contíguo que minimiza |A-B|
// (ordem do álbum preservada, como num LP de verdade).
func dividirLados(faixas []Faixa) (a, b []FaixaLado, durA, durB int) {
	total := duracaoTotal(faixas)
	melhorCorte, melhorDif := len(faixas), total+1
	acum := 0
	for i, f := range faixas {
		acum += f.DuracaoS
		dif := total - 2*acum
		if dif < 0 {
			dif = -dif
		}
		if dif < melhorDif {
			melhorDif, melhorCorte = dif, i+1
		}
	}
	if len(faixas) > 1 && melhorCorte == len(faixas) {
		melhorCorte = len(faixas) - 1 // lado B não fica vazio se há 2+ faixas
	}
	a, b = []FaixaLado{}, []FaixaLado{}
	for i, f := range faixas {
		fl := FaixaLado{Numero: i + 1, Titulo: f.Titulo, DuracaoS: f.DuracaoS, Duracao: formatarDuracao(f.DuracaoS)}
		if i < melhorCorte {
			a = append(a, fl)
			durA += f.DuracaoS
		} else {
			b = append(b, fl)
			durB += f.DuracaoS
		}
	}
	return
}

func esc(s string) string { return html.EscapeString(s) }

// motivoSVG desenha o motivo do gênero (determinístico, semeado).
func motivoSVG(a Album, p Paleta, variante int) string {
	var b strings.Builder
	seed := semente(a) + uint64(variante*7919)
	rnd := func(n int) int { // LCG simples determinístico
		seed = seed*6364136223846793005 + 1442695040888963407
		return int((seed >> 33) % uint64(n))
	}
	sulcos := func(cx, cy int) {
		for r := 300; r >= 60; r -= 24 {
			cor := p.Primaria
			if (r/24)%2 == 0 {
				cor = p.Secundaria
			}
			fmt.Fprintf(&b, `<circle cx="%d" cy="%d" r="%d" fill="none" stroke="%s" stroke-width="10" opacity="0.55"/>`, cx, cy, r, cor)
		}
		fmt.Fprintf(&b, `<circle cx="%d" cy="%d" r="46" fill="%s"/><circle cx="%d" cy="%d" r="10" fill="%s"/>`, cx, cy, p.Acento, cx, cy, p.Fundo)
	}
	raios := func(cx, cy int) {
		for i := 0; i < 24; i++ {
			ang := float64(i) * math.Pi / 12
			cor := p.Primaria
			if i%2 == 0 {
				cor = p.Secundaria
			}
			fmt.Fprintf(&b, `<line x1="%d" y1="%d" x2="%.0f" y2="%.0f" stroke="%s" stroke-width="16" opacity="0.5"/>`,
				cx, cy, float64(cx)+560*math.Cos(ang), float64(cy)+560*math.Sin(ang), cor)
		}
		fmt.Fprintf(&b, `<circle cx="%d" cy="%d" r="120" fill="%s"/>`, cx, cy, p.Acento)
	}
	ondas := func() {
		for linha := 0; linha < 7; linha++ {
			y0 := 240 + linha*52
			cor := p.Primaria
			if linha%2 == 1 {
				cor = p.Secundaria
			}
			b.WriteString(`<path d="M0 ` + fmt.Sprint(y0))
			amp := 18 + rnd(30)
			for x := 0; x <= 800; x += 50 {
				y := y0 + int(float64(amp)*math.Sin(float64(x)/90+float64(linha)))
				fmt.Fprintf(&b, " L%d %d", x, y)
			}
			fmt.Fprintf(&b, `" fill="none" stroke="%s" stroke-width="7" opacity="0.75"/>`, cor)
		}
	}
	grade := func() {
		for i := 0; i <= 8; i++ {
			pos := 80 + i*80
			fmt.Fprintf(&b, `<line x1="%d" y1="120" x2="%d" y2="680" stroke="%s" stroke-width="3" opacity="0.6"/>`, pos, pos, p.Secundaria)
			fmt.Fprintf(&b, `<line x1="80" y1="%d" x2="720" y2="%d" stroke="%s" stroke-width="3" opacity="0.6"/>`, pos, pos, p.Secundaria)
		}
		for i := 0; i < 9; i++ {
			cx, cy := 120+rnd(560), 160+rnd(480)
			cor := p.Primaria
			if i%3 == 0 {
				cor = p.Acento
			}
			fmt.Fprintf(&b, `<circle cx="%d" cy="%d" r="%d" fill="%s" opacity="0.85"/>`, cx, cy, 18+rnd(42), cor)
		}
	}
	equalizador := func() {
		n := len(a.Faixas)
		maxD := 1
		for _, f := range a.Faixas {
			if f.DuracaoS > maxD {
				maxD = f.DuracaoS
			}
		}
		largura := 640 / n
		for i, f := range a.Faixas {
			alt := 80 + 420*f.DuracaoS/maxD
			x := 80 + i*largura
			cor := p.Primaria
			if i%2 == 1 {
				cor = p.Secundaria
			}
			fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="%d" rx="8" fill="%s"/>`, x+4, 640-alt, largura-8, alt, cor)
			fmt.Fprintf(&b, `<circle cx="%d" cy="%d" r="12" fill="%s"/>`, x+largura/2, 640-alt-26, p.Acento)
		}
	}
	switch a.Genero {
	case "rock":
		raios(400, 400)
		sulcos(400, 400)
	case "jazz":
		ondas()
	case "mpb":
		raios(400, 430)
	case "eletronica":
		equalizador()
	case "classica":
		grade()
	case "hip-hop":
		grade()
		equalizador()
	case "sertanejo":
		raios(400, 300)
		ondas()
	case "indie":
		grade()
		sulcos(610, 210)
	}
	return b.String()
}

func capaSVG(a Album, variante int) string {
	p := paletaDe(a, variante)
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="800" height="800" viewBox="0 0 800 800" role="img" aria-label="Capa de %s, de %s">`, esc(a.Album), esc(a.Artista))
	fmt.Fprintf(&b, `<rect width="800" height="800" fill="%s"/>`, p.Fundo)
	b.WriteString(motivoSVG(a, p, variante))
	// faixa de título: posição muda por variante (topo / base / centro-baixo)
	yArtista, yAlbum := 96, 152
	if variante == 1 {
		yArtista, yAlbum = 664, 720
	}
	if variante == 2 {
		yArtista, yAlbum = 560, 616
	}
	ancora, x := "middle", 400
	if variante == 2 {
		ancora, x = "start", 56
	}
	fmt.Fprintf(&b, `<rect x="0" y="%d" width="800" height="128" fill="%s" opacity="0.82"/>`, yArtista-58, p.Fundo)
	fmt.Fprintf(&b, `<text x="%d" y="%d" text-anchor="%s" font-family="Georgia, serif" font-size="34" letter-spacing="6" fill="%s">%s</text>`,
		x, yArtista, ancora, p.Texto, esc(strings.ToUpper(a.Artista)))
	fmt.Fprintf(&b, `<text x="%d" y="%d" text-anchor="%s" font-family="Georgia, serif" font-size="54" font-weight="bold" fill="%s">%s</text>`,
		x, yAlbum, ancora, p.Texto, esc(a.Album))
	fmt.Fprintf(&b, `<text x="756" y="756" text-anchor="end" font-family="monospace" font-size="20" fill="%s">%s · %s</text>`,
		p.Texto, esc(a.Genero), esc(a.Clima))
	b.WriteString(`</svg>`)
	return b.String()
}

func contracapaSVG(a Album, ladoA, ladoB []FaixaLado, durA, durB int) string {
	p := paletaDe(a, 0)
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="800" height="800" viewBox="0 0 800 800" role="img" aria-label="Contracapa de %s">`, esc(a.Album))
	fmt.Fprintf(&b, `<rect width="800" height="800" fill="%s"/>`, p.Fundo)
	fmt.Fprintf(&b, `<rect x="36" y="36" width="728" height="728" fill="none" stroke="%s" stroke-width="3"/>`, p.Primaria)
	fmt.Fprintf(&b, `<text x="400" y="104" text-anchor="middle" font-family="Georgia, serif" font-size="40" font-weight="bold" fill="%s">%s</text>`, p.Texto, esc(a.Album))
	fmt.Fprintf(&b, `<text x="400" y="142" text-anchor="middle" font-family="Georgia, serif" font-size="24" letter-spacing="4" fill="%s">%s</text>`, p.Texto, esc(strings.ToUpper(a.Artista)))
	y := 206
	bloco := func(titulo string, faixas []FaixaLado, dur int) {
		fmt.Fprintf(&b, `<text x="76" y="%d" font-family="monospace" font-size="24" font-weight="bold" fill="%s">%s — %s</text>`, y, p.Primaria, titulo, formatarDuracao(dur))
		y += 38
		for _, f := range faixas {
			fmt.Fprintf(&b, `<text x="96" y="%d" font-family="Georgia, serif" font-size="25" fill="%s">%d. %s</text>`, y, p.Texto, f.Numero, esc(f.Titulo))
			fmt.Fprintf(&b, `<text x="724" y="%d" text-anchor="end" font-family="monospace" font-size="23" fill="%s">%s</text>`, y, p.Texto, f.Duracao)
			y += 36
		}
		y += 22
	}
	bloco("LADO A", ladoA, durA)
	if len(ladoB) > 0 {
		bloco("LADO B", ladoB, durB)
	}
	fmt.Fprintf(&b, `<text x="400" y="724" text-anchor="middle" font-family="monospace" font-size="22" fill="%s">duração total %s · %s · %s · ARA 832</text>`,
		p.Texto, formatarDuracao(durA+durB), esc(a.Genero), esc(a.Clima))
	b.WriteString(`</svg>`)
	return b.String()
}

func gerar(a Album) (Resultado, error) {
	a, err := validar(a)
	if err != nil {
		return Resultado{}, err
	}
	ladoA, ladoB, durA, durB := dividirLados(a.Faixas)
	p := paletaDe(a, 0)
	nomes := []string{"clássica (título no topo)", "invertida (título na base)", "editorial (título à esquerda)"}
	variantes := make([]Variante, 3)
	for i := range variantes {
		variantes[i] = Variante{Nome: nomes[i], SVG: capaSVG(a, i)}
	}
	razao := razaoContraste(p.Texto, p.Fundo)
	return Resultado{
		Artista: a.Artista, Album: a.Album, Genero: a.Genero, Clima: a.Clima,
		Motivo: generosValidos[a.Genero], Paleta: p, Variantes: variantes,
		ContracapaSVG: contracapaSVG(a, ladoA, ladoB, durA, durB),
		LadoA:         ladoA, LadoB: ladoB, DuracaoLadoAS: durA, DuracaoLadoBS: durB,
		DuracaoTotalS: durA + durB, DuracaoTotal: formatarDuracao(durA + durB),
		Contraste: Contraste{TituloFundo: razao, AprovadoAA: razao >= 4.5, Texto: p.Texto, Fundo: p.Fundo},
	}, nil
}

func albumDemo() Album {
	return Album{
		Artista: "Maré Alta", Album: "Sol de Feira", Genero: "mpb", Clima: "ensolarado",
		Faixas: []Faixa{
			{"Abertura da Banca", 184}, {"Café com Rapadura", 226},
			{"Engradado Azul", 198}, {"Feira Livre", 257},
			{"Vinil na Sacola", 213}, {"Tarde de Sábado", 241},
			{"Agulha e Sulco", 176}, {"Último Disco", 289},
		},
	}
}
