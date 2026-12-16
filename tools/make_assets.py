#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (PIL, determinístico)."""
import pathlib
from PIL import Image, ImageDraw, ImageFont

RAIZ = pathlib.Path(__file__).resolve().parent.parent
PAPEL = (244, 239, 226); TINTA = (38, 48, 58); VERMELHO = (179, 64, 46)
CREME = (253, 246, 227); GRADE = (226, 217, 196)

def fonte(tam):
    for nome in ("DejaVuSerif.ttf", "DejaVuSans.ttf"):
        try:
            return ImageFont.truetype(nome, tam)
        except OSError:
            continue
    return ImageFont.load_default()

SALAS = [("Origens", [1, 2, 3, 4]), ("Travessia", [5, 6, 7, 8]), ("Horizonte", [9, 10, 11, 12])]

def desenha(destacada=12):
    img = Image.new("RGB", (1200, 750), PAPEL)
    d = ImageDraw.Draw(img)
    for x in range(0, 1200, 34):
        d.line([(x, 0), (x, 750)], fill=GRADE)
    for y in range(0, 750, 34):
        d.line([(0, y), (1200, y)], fill=GRADE)
    d.text((48, 36), "Maré de Papel — planta do percurso", font=fonte(38), fill=TINTA)
    d.text((48, 88), "ARA 898 · Curadoria de Exposições · 12 obras · 3 salas", font=fonte(20), fill=(107, 98, 80))
    pontos = {}
    for i, (nome, obras) in enumerate(SALAS):
        x0 = 48 + i * 376; x1 = x0 + 352; y0, y1 = 140, 560
        d.rectangle([x0, y0, x1, y1], fill=(251, 248, 239), outline=TINTA, width=9)
        d.text(((x0 + x1) // 2, y0 + 22), nome, font=fonte(26), fill=TINTA, anchor="ma")
        d.rectangle([(x0 + x1) // 2 - 28, y1 - 5, (x0 + x1) // 2 + 28, y1 + 5], fill=PAPEL)
        pos = [(x0 + 110, y0 + 90), (x0 + 242, y0 + 90), (x0 + 110, y1 - 70), (x0 + 242, y1 - 70)]
        for numero, p in zip(obras, pos):
            pontos[numero] = p
    ordem = [pontos[n] for n in range(1, 13)]
    for a, b in zip(ordem, ordem[1:]):
        passos = 14
        for k in range(passos):
            if k % 2 == 0:
                p1 = (a[0] + (b[0] - a[0]) * k / passos, a[1] + (b[1] - a[1]) * k / passos)
                p2 = (a[0] + (b[0] - a[0]) * (k + 1) / passos, a[1] + (b[1] - a[1]) * (k + 1) / passos)
                d.line([p1, p2], fill=VERMELHO, width=3)
    for numero, (x, y) in pontos.items():
        fundo = VERMELHO if numero == destacada else CREME
        texto = CREME if numero == destacada else TINTA
        d.ellipse([x - 24, y - 24, x + 24, y + 24], fill=fundo, outline=TINTA, width=3)
        d.text((x, y), str(numero), font=fonte(20), fill=texto, anchor="mm")
    d.text((48, 600), "Narrativa: origem → trabalho → viagem → memória → horizonte → retorno", font=fonte(24), fill=TINTA)
    d.rectangle([48, 650, 560, 674], outline=TINTA, width=2, fill=(232, 223, 201))
    d.rectangle([48, 650, 48 + int(512 * 0.846), 674], fill=VERMELHO)
    d.text((580, 648), "fluxo 110/130 visitantes/hora · gargalo: Travessia", font=fonte(20), fill=TINTA)
    return img

def main():
    assets = RAIZ / "assets"; assets.mkdir(exist_ok=True)
    desenha(12).save(assets / "print.png")
    quadros = [desenha(n).resize((800, 500)) for n in range(1, 13)]
    quadros += [quadros[-1]] * 3
    quadros[0].save(assets / "demo.gif", save_all=True, append_images=quadros[1:],
                    duration=420, loop=0)
    print("print.png e demo.gif gerados")

if __name__ == "__main__":
    main()
