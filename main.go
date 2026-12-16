package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

const versao = "1.0.0"
const portaPadrao = 8320

const ajuda = `ARA 832 — Capas de Álbuns
Arte de disco que combina com o som: capa e contracapa procedurais
em SVG, 100% locais (Go, só biblioteca padrão).

Uso:
  ara832 demo                              álbum fictício fixo, offline
  ara832 capa <album.json> [--saida capa.svg] [--contracapa contracapa.svg] [--json]
                                           gera capa (variante 1) e contracapa
  ara832 grafico [arquivo]                 barras das durações por faixa/lado
                                           (padrão: assets/grafico.svg)
  ara832 serve [porta|--porta 8320]        engradado de feira em http://127.0.0.1:8320
  ara832 --version                         mostra a versão
  ara832 --help                            esta ajuda

Entrada JSON: {"artista","album","genero","clima","faixas":[{"titulo","duracao_s"}]}
Gêneros: rock, jazz, mpb, eletronica, classica, hip-hop, sertanejo, indie.
Climas: ensolarado, noturno, melancolico, festivo, minimalista.
Nada é enviado para a rede: o servidor escuta só em 127.0.0.1.
`

func falhar(codigo int, formato string, args ...any) {
	fmt.Fprintf(os.Stderr, "erro: "+formato+"\n", args...)
	os.Exit(codigo)
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		io.WriteString(os.Stdout, ajuda)
		return
	}
	switch args[0] {
	case "help", "-h", "--help", "ajuda":
		io.WriteString(os.Stdout, ajuda)
	case "versao", "--version", "-v":
		fmt.Printf("ARA 832 Capas de Álbuns %s\n", versao)
	case "demo":
		fmt.Print(rodarDemo())
	case "grafico":
		destino := "assets/grafico.svg"
		if len(args) > 1 {
			destino = args[1]
		}
		if err := os.WriteFile(destino, []byte(graficoSVG()), 0o644); err != nil {
			falhar(1, "%v", err)
		}
		fmt.Printf("gráfico gravado em %s\n", destino)
	case "serve", "servir":
		porta := portaPadrao
		resto := args[1:]
		for i := 0; i < len(resto); i++ {
			v := resto[i]
			if v == "--porta" || v == "-porta" {
				if i+1 >= len(resto) {
					falhar(2, "uso: ara832 serve [--porta 8320]")
				}
				i++
				v = resto[i]
			} else if strings.HasPrefix(v, "--porta=") {
				v = strings.TrimPrefix(v, "--porta=")
			}
			p, err := strconv.Atoi(v)
			if err != nil || p < 1 || p > 65535 {
				falhar(2, "porta inválida: %s", v)
			}
			porta = p
		}
		if err := servir(porta); err != nil {
			falhar(1, "%v", err)
		}
	case "capa":
		if len(args) < 2 {
			falhar(2, "uso: ara832 capa <album.json> [--saida capa.svg] [--contracapa contracapa.svg] [--json]")
		}
		saida, contracapa, comoJSON := "capa.svg", "contracapa.svg", false
		for i := 2; i < len(args); i++ {
			switch {
			case args[i] == "--json":
				comoJSON = true
			case args[i] == "--saida" && i+1 < len(args):
				i++
				saida = args[i]
			case strings.HasPrefix(args[i], "--saida="):
				saida = strings.TrimPrefix(args[i], "--saida=")
			case args[i] == "--contracapa" && i+1 < len(args):
				i++
				contracapa = args[i]
			case strings.HasPrefix(args[i], "--contracapa="):
				contracapa = strings.TrimPrefix(args[i], "--contracapa=")
			default:
				falhar(2, "opção desconhecida: %s", args[i])
			}
		}
		dados, err := os.ReadFile(args[1])
		if err != nil {
			falhar(1, "%v", err)
		}
		var album Album
		if err := json.Unmarshal(dados, &album); err != nil {
			falhar(1, "JSON inválido em %s: %v", args[1], err)
		}
		res, err := gerar(album)
		if err != nil {
			falhar(1, "%v", err)
		}
		if comoJSON {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			_ = enc.Encode(res)
			return
		}
		if err := os.WriteFile(saida, []byte(res.Variantes[0].SVG+"\n"), 0o644); err != nil {
			falhar(1, "%v", err)
		}
		if err := os.WriteFile(contracapa, []byte(res.ContracapaSVG+"\n"), 0o644); err != nil {
			falhar(1, "%v", err)
		}
		fmt.Printf("%s — %s (%s/%s, motivo: %s)\n", res.Artista, res.Album, res.Genero, res.Clima, res.Motivo)
		fmt.Printf("capa 800×800 em %s · contracapa em %s\n", saida, contracapa)
		fmt.Printf("lado A %s · lado B %s · total %s · contraste %.2f:1\n",
			formatarDuracao(res.DuracaoLadoAS), formatarDuracao(res.DuracaoLadoBS), res.DuracaoTotal, res.Contraste.TituloFundo)
	default:
		falhar(2, "comando desconhecido: %s (veja --help)", args[0])
	}
}
