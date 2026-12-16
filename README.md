# ARA 832 — Capas de Álbuns

![demo do ARA 832: o LP da frente do engradado desliza e vira para a contracapa](assets/demo.gif)

<img src="assets/logo.svg" width="120" alt="Logo do ARA 832: engradado com LPs e etiqueta de preço">

> **Arte de disco que combina com o som.** Capa e contracapa procedurais em
> SVG, desenhadas a partir do gênero, do clima e das durações das faixas —
> 100% locais, em Go, só com a biblioteca padrão.

Você informa artista, álbum, gênero, clima e a lista de faixas; o ARA 832
remexa o engradado e devolve **3 variantes de capa quadrada 800×800**, a
**contracapa com a tracklist numerada**, a **divisão lado A/B equilibrada**
(ordem do álbum preservada, como num LP de verdade), a **paleta
determinística** derivada de artista+álbum+gênero+clima e o **contraste
título×fundo** conferido. Mesma entrada, mesma capa, byte a byte — nada de
aleatoriedade escondida, nada sai da sua máquina.

## O que ele faz

- **Motivo por gênero** (8 gêneros): rock = sulcos de vinil e raios;
  jazz = ondas sonoras; mpb = raios de sol; eletrônica = barras de
  equalizador **derivadas das durações das faixas**; clássica = grade
  geométrica; hip-hop = equalizador + grade; sertanejo = raios + ondas;
  indie = grade + sulcos.
- **Paleta por clima** (ensolarado, noturno, melancólico, festivo,
  minimalista), escolhida deterministicamente por hash de
  artista+álbum+gênero+clima; o texto é preto ou branco, o de maior
  contraste com o fundo (razão WCAG reportada, com selo AA ≥ 4,5:1).
- **3 variantes** de composição: título no topo, na base e editorial
  (à esquerda), cada uma com sua variação de paleta/motivo.
- **Contracapa SVG** com tracklist numerada, duração de cada faixa,
  subtotal por lado e duração total.
- **Lado A/B equilibrado**: ponto de corte contíguo que minimiza a
  diferença de duração entre os lados.
- **Validação clara**: faixas vazias, duração inválida, gênero ou clima
  desconhecidos viram erro explicando o que corrigir (acentos e caixa são
  aceitos: `Eletrônica`/`Melancólico` funcionam).

## Demo (saída real)

```console
$ ./bin/ara832 demo
ARA 832 — Capas de Álbuns · demo (álbum fictício, offline)
artista: Maré Alta
álbum:   Sol de Feira
gênero:  mpb (motivo: raios de sol)
clima:   ensolarado
paleta:  fundo #fef3c7 · primária #ea580c · secundária #0369a1 · acento #164e63 · texto #111111
contraste título×fundo: 16.96:1 (AA: true)
variantes de capa 800×800: 3 (clássica (título no topo); invertida (título na base); editorial (título à esquerda))
lado A (14:25):
  1. Abertura da Banca      3:04
  2. Café com Rapadura      3:46
  3. Engradado Azul         3:18
  4. Feira Livre            4:17
lado B (15:19):
  5. Vinil na Sacola        3:33
  6. Tarde de Sábado        4:01
  7. Agulha e Sulco         2:56
  8. Último Disco           4:49
duração total: 29:44 (1784s) · diferença entre lados: 54s
capa e contracapa em SVG: rode `ara832 capa exemplo/album-demo.json`
```

## A banca (interface web)

![print do engradado de feira de discos com a capa da demo](assets/print.png)

A interface é um **engradado de feira de discos**: caixa de madeira com
ripas, LPs inclinados um atrás do outro (a capa da frente visível, as
seguintes espiando), etiquetas de preço redondas coladas (“só R$ 25 na
feira”, “RARO! 1ª prensagem”), a **divisória de papelão** com os controles
escritos à mão e o botão **↻ virar o disco** para ver a contracapa.

## Durações por faixa e lado

![gráfico de barras das durações da demo, coloridas por lado A/B](assets/grafico.svg)

Gerado pelo próprio código (`./bin/ara832 grafico`), determinístico byte
a byte — o `make check` regenera e faz `diff`.

## Como rodar

Requer Go 1.22+. Sem dependências externas.

```bash
./bin/ara832 demo                                   # álbum fictício fixo
./bin/ara832 capa exemplo/album-demo.json           # gera capa.svg + contracapa.svg
./bin/ara832 capa meu-album.json --saida frente.svg --contracapa verso.svg
./bin/ara832 capa meu-album.json --json             # tudo em JSON (3 variantes etc.)
./bin/ara832 grafico                                # assets/grafico.svg
./bin/ara832 serve                                  # http://127.0.0.1:8320
./bin/ara832 serve --porta 8320                     # idem, explícito
make test                                           # go vet + go test
make check                                          # testes + gráfico com diff + demo + capa
```

Formato de entrada (`exemplo/album-demo.json`):

```json
{
  "artista": "Maré Alta",
  "album": "Sol de Feira",
  "genero": "mpb",
  "clima": "ensolarado",
  "faixas": [{"titulo": "Abertura da Banca", "duracao_s": 184}]
}
```

Gêneros: `rock`, `jazz`, `mpb`, `eletronica`, `classica`, `hip-hop`,
`sertanejo`, `indie`. Climas: `ensolarado`, `noturno`, `melancolico`,
`festivo`, `minimalista`.

## API JSON (só em 127.0.0.1:8320)

| Rota | Descrição |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara832","porta":8320}` |
| `GET /api/demo` | resultado completo do álbum fictício |
| `POST /api/capa` | mesmo JSON do exemplo → paleta, 3 variantes (SVG), contracapa (SVG), lados A/B, duração total e contraste |

Erros voltam como `400 {"erro": "..."}`; o corpo do POST é limitado a
64 KiB e as respostas levam headers seguros (`no-store`, `nosniff`,
`X-Frame-Options: DENY`, CSP restritiva).

## Testes

12 testes Go (`capa_test.go`, `web_test.go`): paleta determinística e
contraste, motivos dos 8 gêneros, partição A/B equilibrada/completa/ótima,
total e contracapa com todas as faixas, validações, demo/gráfico
determinísticos, álbum de uma faixa só e a web via `httptest`
(health/demo/POST/erros/página).

```bash
make check
```

## Privacidade

Tudo roda na sua máquina: o servidor escuta **só em 127.0.0.1**, sem CDN,
sem telemetria, sem rede externa. Seus álbuns nunca saem da banca.

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja [LICENSE](LICENSE).
