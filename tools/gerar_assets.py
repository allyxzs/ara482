#!/usr/bin/env python3
"""Gera assets/demo.gif e assets/print.png (820x460) a partir da saída
real de `./ara482 demo` — os números desenhados são os da demo, não
valores inventados. Requer Pillow e Go no PATH (ou ~/go-toolchain)."""
import math
import os
import re
import shutil
import subprocess
import sys

from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
LARGURA, ALTURA = 820, 460

ACO_ESCURO = (35, 39, 44)
PAREDE = (43, 47, 51)
ACO = (74, 80, 88)
ACO_CLARO = (106, 114, 125)
AMARELO = (242, 183, 5)
PAPEL = (232, 224, 200)
VERMELHO = (179, 57, 46)
VERDE = (93, 138, 74)
TEXTO = (242, 233, 216)
CINZA = (185, 192, 200)
PRETO = (20, 23, 26)


def fonte(tamanho, negrito=False, mono=False):
    candidatos = []
    if mono:
        candidatos = ["/usr/share/fonts/truetype/dejavu/DejaVuSansMono-Bold.ttf" if negrito
                      else "/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf"]
    else:
        candidatos = ["/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if negrito
                      else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"]
    for caminho in candidatos:
        if os.path.exists(caminho):
            return ImageFont.truetype(caminho, tamanho)
    return ImageFont.load_default()


def valores_da_demo():
    go = shutil.which("go") or os.path.expanduser("~/go-toolchain/bin/go")
    saida = subprocess.run([go, "run", ".", "demo"], cwd=RAIZ,
                           capture_output=True, text=True, check=True).stdout
    original = int(re.search(r"original: (\d+) bytes", saida).group(1))
    entropia = re.search(r"entropia ([\d.]+) bits/byte", saida).group(1)
    estimativa = int(re.search(r"estimativa antes de comprimir.*~(\d+) bytes", saida).group(1))
    melhor = re.search(r"melhor: (\w+) nível (-?\d+) — \d+ -> (\d+) bytes \(razão ([\d.]+), economia de ([\d.]+)%\)", saida)
    linhas = {}
    for m in re.finditer(r"^(gzip|zlib|flate)\s+(-?\d+)\s+.+?\s+(\d+)\s+(-?[\d.]+)%", saida, re.M):
        linhas[(m.group(1), int(m.group(2)))] = (int(m.group(3)), float(m.group(4)))
    return {
        "original": original, "entropia": entropia, "estimativa": estimativa,
        "melhor_formato": melhor.group(1), "melhor_nivel": int(melhor.group(2)),
        "melhor_bytes": int(melhor.group(3)), "economia": float(melhor.group(5)),
        "linhas": linhas,
    }


def zebra(d, x0, y0, x1, y1):
    d.rectangle([x0, y0, x1, y1], fill=PRETO, outline=PRETO, width=2)
    x = x0 - (y1 - y0)
    while x < x1:
        d.polygon([(x, y1), (x + 16, y1), (x + 16 + (y1 - y0), y0), (x + (y1 - y0), y0)], fill=AMARELO)
        x += 32
    d.rectangle([x0, y0, x1, y1], outline=PRETO, width=2)


def desenhar(v, progresso):
    """progresso 0..1: pistão desce, material encolhe, agulha sobe."""
    img = Image.new("RGB", (LARGURA, ALTURA), PAREDE)
    d = ImageDraw.Draw(img)
    for x in range(0, LARGURA, 92):
        d.line([(x, 0), (x, ALTURA)], fill=(37, 41, 45), width=2)
    zebra(d, 0, 0, LARGURA, 16)
    d.text((28, 26), "ARA 482 Compressor", font=fonte(30, True), fill=TEXTO)
    d.text((28, 62), "prensa hidráulica de arquivos · gzip/zlib/flate · 100% local",
           font=fonte(15), fill=CINZA)

    # ---- prensa (esquerda) ----
    px0, px1 = 44, 400
    d.rectangle([px0, 96, px1, 128], fill=ACO, outline=PRETO, width=3)
    d.text(((px0 + px1) / 2, 112), "PRENSA HIDRÁULICA", font=fonte(14, True),
           fill=AMARELO, anchor="mm")
    d.rectangle([px0, 96, px0 + 24, 392], fill=(61, 67, 76), outline=PRETO, width=3)
    d.rectangle([px1 - 24, 96, px1, 392], fill=(61, 67, 76), outline=PRETO, width=3)
    centro = (px0 + px1) / 2
    d.rectangle([centro - 44, 128, centro + 44, 172], fill=(86, 94, 104), outline=PRETO, width=3)
    for sinal in (-1, 1):
        d.rectangle([centro + sinal * 58 - 8, 140, centro + sinal * 58 + 8, 152],
                    fill=VERMELHO, outline=PRETO, width=2)
    descida = int(96 * progresso)
    d.rectangle([centro - 14, 172, centro + 14, 196 + descida], fill=(207, 214, 222),
                outline=PRETO, width=3)
    sapata_y = 196 + descida
    d.rectangle([px0 + 44, sapata_y, px1 - 44, sapata_y + 26], fill=ACO_CLARO,
                outline=PRETO, width=3)
    d.text((centro, sapata_y + 13), "SAPATA", font=fonte(11, True), fill=TEXTO, anchor="mm")
    # material: bloco de papel que encolhe conforme a economia
    mesa_y = 352
    altura_bloco = int(96 - 70 * progresso)
    bloco_y = mesa_y - altura_bloco
    d.rectangle([px0 + 56, bloco_y, px1 - 56, mesa_y], fill=PAPEL, outline=PRETO, width=3)
    for i in range(1, 6):
        y = bloco_y + altura_bloco * i // 6
        d.line([(px0 + 66, y), (px1 - 66, y)], fill=(160, 140, 90), width=2)
    atual = int(v["original"] + (v["melhor_bytes"] - v["original"]) * progresso)
    d.text((centro, bloco_y + altura_bloco / 2), f"{atual} bytes",
           font=fonte(17, True, mono=True), fill=(42, 36, 23), anchor="mm")
    zebra(d, px0 + 24, mesa_y, px1 - 24, mesa_y + 18)
    d.rectangle([px0, mesa_y + 18, px1, mesa_y + 36], fill=(49, 54, 61), outline=PRETO, width=3)

    # ---- manômetro (direita) ----
    gx, gy, raio = 598, 196, 104
    d.ellipse([gx - raio - 8, gy - raio - 8, gx + raio + 8, gy + raio + 8],
              fill=(28, 31, 35), outline=PRETO, width=3)
    d.ellipse([gx - raio, gy - raio, gx + raio, gy + raio], fill=PAPEL, outline=PRETO, width=3)
    for i in range(11):
        ang = math.radians(-120 + i * 24)
        x1, y1 = gx + 80 * math.sin(ang), gy - 80 * math.cos(ang)
        x2, y2 = gx + 92 * math.sin(ang), gy - 92 * math.cos(ang)
        d.line([(x1, y1), (x2, y2)], fill=(42, 36, 23), width=3)
        xt, yt = gx + 66 * math.sin(ang), gy - 66 * math.cos(ang)
        d.text((xt, yt), str(i * 10), font=fonte(12, mono=True), fill=(42, 36, 23), anchor="mm")
    economia_atual = v["economia"] * progresso
    ang = math.radians(-120 + min(100, economia_atual) * 2.4)
    d.line([(gx, gy), (gx + 76 * math.sin(ang), gy - 76 * math.cos(ang))],
           fill=VERMELHO, width=6)
    d.ellipse([gx - 11, gy - 11, gx + 11, gy + 11], fill=ACO, outline=PRETO, width=2)
    d.text((gx, gy + 42), "ECONOMIA %", font=fonte(14, True, mono=True),
           fill=(42, 36, 23), anchor="mm")
    d.text((gx, gy + 68), f"{economia_atual:.1f}%", font=fonte(22, True, mono=True),
           fill=(42, 36, 23), anchor="mm")

    # ---- plaqueta com os números reais ----
    linhas = [
        f"original {v['original']} B · entropia {v['entropia']} bits/B",
        f"estimativa antes: ~{v['estimativa']} B (gzip 6)",
        f"melhor: {v['melhor_formato']} nível {v['melhor_nivel']} = {v['melhor_bytes']} B",
        f"gzip 9 = {v['linhas'][('gzip', 9)][0]} B · zlib 9 = {v['linhas'][('zlib', 9)][0]} B",
        "original nunca é apagado",
    ]
    y = 322
    for linha in linhas:
        d.text((448, y), linha, font=fonte(15, mono=True), fill=TEXTO)
        y += 22
    d.text((28, ALTURA - 30), "./ara482 demo · serve em 127.0.0.1:4820 · sem rede, sem nuvem",
           font=fonte(14, mono=True), fill=CINZA)
    return img


def main():
    v = valores_da_demo()
    quadros = []
    total = 30
    for i in range(total):
        t = i / (total - 1)
        progresso = 1 - (1 - t) ** 3  # ease-out, como pistão hidráulico
        quadros.append(desenhar(v, progresso))
    quadros += [quadros[-1]] * 10  # segura o resultado final
    destino_gif = os.path.join(RAIZ, "assets", "demo.gif")
    destino_png = os.path.join(RAIZ, "assets", "print.png")
    quadros[0].save(destino_gif, save_all=True, append_images=quadros[1:],
                    duration=90, loop=0, optimize=True)
    desenhar(v, 1.0).save(destino_png)
    print(f"demo.gif e print.png gerados ({LARGURA}x{ALTURA}) com os valores reais da demo:")
    print(f"  original {v['original']} B -> {v['melhor_formato']} nível {v['melhor_nivel']} "
          f"{v['melhor_bytes']} B (economia de {v['economia']}%)")


if __name__ == "__main__":
    sys.exit(main())
