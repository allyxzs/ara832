#!/usr/bin/env python3
"""Desenha assets/print.png e assets/demo.gif do ARA 832 com PIL.

A cena é o engradado de feira de discos com a capa real da demo:
a paleta vem do próprio binário (`capa exemplo/album-demo.json --json`),
com reserva fixa se ele ainda não estiver compilado.
"""
import json
import math
import subprocess
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

RAIZ = Path(__file__).resolve().parent.parent
ASSETS = RAIZ / "assets"

PALETA_RESERVA = {"fundo": "#fef3c7", "primaria": "#ea580c",
                  "secundaria": "#0369a1", "acento": "#164e63", "texto": "#111111"}


def paleta_demo():
    try:
        saida = subprocess.run(
            [str(RAIZ / "bin" / "ara832"), "capa", "exemplo/album-demo.json", "--json"],
            cwd=RAIZ, capture_output=True, text=True, timeout=60, check=True)
        return json.loads(saida.stdout)["paleta"]
    except Exception:
        return PALETA_RESERVA


def fonte(tamanho, negrito=False):
    nomes = ["DejaVuSerif-Bold.ttf" if negrito else "DejaVuSerif.ttf",
             "DejaVuSans-Bold.ttf" if negrito else "DejaVuSans.ttf"]
    for nome in nomes:
        for base in ("/usr/share/fonts/truetype/dejavu/", "/usr/share/fonts/"):
            try:
                return ImageFont.truetype(base + nome, tamanho)
            except OSError:
                continue
    return ImageFont.load_default()


def hex_rgb(h):
    return tuple(int(h[i:i + 2], 16) for i in (1, 3, 5))


def desenhar_capa(tamanho, paleta, verso=False):
    """Capa (ou contracapa) da demo, desenhada com a paleta real."""
    img = Image.new("RGB", (tamanho, tamanho), hex_rgb(paleta["fundo"]))
    d = ImageDraw.Draw(img)
    cx = cy = tamanho // 2
    if not verso:
        for i in range(24):  # raios de sol (mpb)
            ang = i * math.pi / 12
            cor = paleta["primaria"] if i % 2 else paleta["secundaria"]
            d.line([cx, cy, cx + tamanho * math.cos(ang), cy + tamanho * math.sin(ang)],
                   fill=hex_rgb(cor), width=max(4, tamanho // 28))
        r = tamanho // 5
        d.ellipse([cx - r, cy - r, cx + r, cy + r], fill=hex_rgb(paleta["acento"]))
        faixa = tamanho // 6
        d.rectangle([0, 0, tamanho, faixa], fill=hex_rgb(paleta["fundo"]))
        d.text((cx, faixa // 4), "MARÉ ALTA", font=fonte(tamanho // 20), anchor="mm",
               fill=hex_rgb(paleta["texto"]))
        d.text((cx, faixa * 3 // 4), "Sol de Feira", font=fonte(tamanho // 12, True),
               anchor="mm", fill=hex_rgb(paleta["texto"]))
    else:
        d.rectangle([14, 14, tamanho - 14, tamanho - 14], outline=hex_rgb(paleta["primaria"]), width=3)
        d.text((cx, tamanho // 9), "Sol de Feira", font=fonte(tamanho // 13, True),
               anchor="mm", fill=hex_rgb(paleta["texto"]))
        faixas = ["LADO A — 14:25", "1. Abertura da Banca  3:04", "2. Café com Rapadura  3:46",
                  "3. Engradado Azul  3:18", "4. Feira Livre  4:17", "",
                  "LADO B — 15:19", "5. Vinil na Sacola  3:33", "6. Tarde de Sábado  4:01",
                  "7. Agulha e Sulco  2:56", "8. Último Disco  4:49", "", "total 29:44"]
        y = tamanho // 5
        for linha in faixas:
            cor = paleta["primaria"] if linha.startswith("LADO") else paleta["texto"]
            d.text((tamanho // 10, y), linha, font=fonte(tamanho // 22), fill=hex_rgb(cor))
            y += tamanho // 17
    return img


def cena(paleta, desloc=0, virando=0.0):
    """Engradado com LPs inclinados; `virando` 0..1 anima o LP da frente."""
    L, A = 1200, 760
    img = Image.new("RGB", (L, A), (58, 42, 26))
    d = ImageDraw.Draw(img)
    for x in range(0, L, 120):
        d.rectangle([x, 0, x + 58, A], fill=(51, 36, 22))
    d.text((L // 2, 44), "ARA 832 — Capas de Álbuns", font=fonte(40, True),
           anchor="mm", fill=(247, 232, 201))
    d.text((L // 2, 88), "arte de disco que combina com o som · engradado de feira",
           font=fonte(22), anchor="mm", fill=(217, 195, 154))
    # divisória de papelão à direita
    d.rounded_rectangle([820, 140, 1150, 640], 10, fill=(201, 168, 119))
    d.text((845, 175), "encomenda da banca", font=fonte(25, True), fill=(74, 47, 24))
    for i, linha in enumerate(["artista: Maré Alta", "álbum: Sol de Feira",
                               "gênero: mpb", "clima: ensolarado", "",
                               "lado A 14:25", "lado B 15:19", "total 29:44"]):
        d.text((845, 235 + i * 42), linha, font=fonte(24), fill=(43, 29, 18))
        d.line([845, 268 + i * 42, 1125, 268 + i * 42], fill=(138, 106, 63), width=2)
    # engradado
    d.rounded_rectangle([60, 150, 780, 660], 8, fill=(138, 90, 51))
    # LPs de trás, inclinados, espiando
    cores_atras = ["#1d7874", "#111827", "#7c1d3f"]
    for i, cor in enumerate(cores_atras):
        lp = Image.new("RGB", (360, 360), hex_rgb(cor))
        dd = ImageDraw.Draw(lp)
        dd.ellipse([95, 95, 265, 265], fill=(20, 20, 20))
        dd.ellipse([155, 155, 205, 205], fill=hex_rgb(paleta["primaria"]))
        lp = lp.rotate([3.4, -1.6, 2.2][i], expand=True, fillcolor=(138, 90, 51))
        img.paste(lp, (330 + i * 45, 118 - i * 6))
    # LP da frente (capa real da demo; vira para a contracapa)
    frente = desenhar_capa(440, paleta, verso=virando > 0.5)
    largura = max(30, int(440 * abs(math.cos(virando * math.pi))))
    frente = frente.resize((largura, 440)).rotate(-1.2, expand=True, fillcolor=(138, 90, 51))
    img.paste(frente, (110 + desloc + (440 - largura) // 2, 165))
    # ripas da frente do engradado
    for y in (560, 600, 640):
        d.rectangle([60, y, 780, y + 30], fill=(150, 98, 47))
        d.line([60, y, 780, y], fill=(110, 69, 37), width=4)
    d.text((95, 615), "ARA 832 · FEIRA", font=fonte(26, True), fill=(74, 47, 24))
    # etiquetas redondas
    for (ex, ey, r, linhas, fundo) in [
            (560, 190, 58, ["só", "R$ 25", "na feira"], (253, 246, 216)),
            (690, 470, 48, ["RARO!", "1ª prens."], (253, 226, 226))]:
        d.ellipse([ex - r, ey - r, ex + r, ey + r], fill=fundo, outline=(180, 83, 9), width=3)
        for j, linha in enumerate(linhas):
            d.text((ex, ey + (j - (len(linhas) - 1) / 2) * 26), linha,
                   font=fonte(24 if linha.startswith("R$") else 19, True),
                   anchor="mm", fill=(124, 45, 18))
    return img


def main():
    ASSETS.mkdir(exist_ok=True)
    paleta = paleta_demo()
    cena(paleta).save(ASSETS / "print.png")
    quadros = []
    for i in range(28):  # desliza, vira (contracapa), volta
        t = i / 27
        if t < 0.3:
            desloc, virando = int(70 * t / 0.3), 0.0
        elif t < 0.7:
            desloc, virando = 70, (t - 0.3) / 0.4
        else:
            desloc, virando = int(70 * (1 - (t - 0.7) / 0.3)), 1.0 - (t - 0.7) / 0.3
        quadros.append(cena(paleta, desloc, virando).resize((800, 507)))
    quadros[0].save(ASSETS / "demo.gif", save_all=True, append_images=quadros[1:],
                    duration=110, loop=0)
    print("assets/print.png e assets/demo.gif gravados (paleta", paleta["fundo"], ")")


if __name__ == "__main__":
    main()
