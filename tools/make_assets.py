#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460) do ARA 632.

Cena: balcão de expedição de correio — tampo de madeira, balança de
ponteiro, caixas de papelão com fita, etiquetas e carimbo POSTAR.
O GIF anima uma caixa atravessando a ponte de entregas, do balcão
( pedidos) às transportadoras, com o ponteiro da balança subindo.
Dados reais da demo: 5 remessas, R$ 323,12.
"""
import os

from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.join(os.path.dirname(__file__), "..")
LARG, ALT = 820, 460

MADEIRA = (138, 98, 56)
MADEIRA_ESCURA = (109, 74, 38)
PAPELAO = (198, 154, 94)
PAPELAO_ESCURO = (168, 124, 68)
FITA = (230, 214, 170)
CREME = (253, 246, 224)
PAPEL = (243, 231, 207)
TINTA = (61, 42, 24)
AZUL = (49, 89, 127)
VERDE = (46, 107, 79)
TERRACOTA = (179, 84, 30)
CINZA = (122, 92, 61)

ETIQUETAS = [
    ("Linha Leve", "LL000001-0BR", "Ana Fictícia · 01310-100", "1,200 kg · R$ 16,50 · 2 dias"),
    ("Rota Nacional", "RN000001-0BR", "Carla Modelo · 30130-010", "12,000 kg · R$ 86,20 · 3 dias"),
    ("Carga Sul", "CS000001-5BR", "Diego Amostra · 90010-150", "30,000 kg · R$ 154,00 · 8 dias"),
]


def fonte(tamanho, negrito=False):
    candidatos = [
        "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if negrito
        else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
        "/usr/share/fonts/truetype/dejavu/DejaVuSerif-Bold.ttf" if negrito
        else "/usr/share/fonts/truetype/dejavu/DejaVuSerif.ttf",
    ]
    for caminho in candidatos:
        if os.path.exists(caminho):
            return ImageFont.truetype(caminho, tamanho)
    return ImageFont.load_default()


def caixa_papelao(d, x, y, w, h):
    d.rectangle([x, y, x + w, y + h], fill=PAPELAO, outline=MADEIRA_ESCURA, width=2)
    d.rectangle([x + w // 2 - 13, y, x + w // 2 + 13, y + h], fill=FITA)
    d.line([x, y + 14, x + w, y + 14], fill=PAPELAO_ESCURO, width=2)
    # setas "este lado para cima"
    for sx in (x + 16, x + w - 26):
        d.line([sx, y + h - 12, sx, y + h - 30], fill=TINTA, width=3)
        d.polygon([(sx - 6, y + h - 28), (sx + 6, y + h - 28), (sx, y + h - 40)], fill=TINTA)


def etiqueta(d, x, y, transp, codigo, linha1, linha2, carimbo=True):
    d.rectangle([x, y, x + 252, y + 104], fill=CREME, outline=(179, 155, 109), width=2)
    d.text((x + 12, y + 9), transp, font=fonte(14, True), fill=TINTA)
    d.text((x + 12, y + 30), codigo, font=fonte(13, True), fill=AZUL)
    d.text((x + 12, y + 50), linha1, font=fonte(12), fill=TINTA)
    d.text((x + 12, y + 68), linha2, font=fonte(12), fill=TINTA)
    bx = x + 12
    for i, largura in enumerate([2, 1, 3, 1, 2, 4, 1, 2, 1, 3, 2, 1, 4, 2, 1, 3]):
        d.rectangle([bx, y + 86, bx + largura, y + 98], fill=TINTA)
        bx += largura + 3
    if carimbo:
        camada = Image.new("RGBA", (110, 40), (0, 0, 0, 0))
        cd = ImageDraw.Draw(camada)
        cd.rectangle([2, 2, 107, 37], outline=VERDE + (220,), width=3)
        cd.text((14, 9), "POSTAR", font=fonte(18, True), fill=VERDE + (220,))
        camada = camada.rotate(11, expand=True, resample=Image.BICUBIC)
        return camada, (x + 140, y + 56)
    return None, None


def balanca(d, cx, cy, fracao):
    """Balança de ponteiro; fracao 0..1 do mostrador."""
    d.ellipse([cx - 62, cy - 62, cx + 62, cy + 62], fill=CREME, outline=AZUL, width=6)
    import math
    for i in range(11):
        ang = math.radians(210 - i * 24)
        x1, y1 = cx + 46 * math.cos(ang), cy - 46 * math.sin(ang)
        x2, y2 = cx + 55 * math.cos(ang), cy - 55 * math.sin(ang)
        d.line([x1, y1, x2, y2], fill=CINZA, width=2)
    ang = math.radians(210 - fracao * 240)
    d.line([cx, cy, cx + 48 * math.cos(ang), cy - 48 * math.sin(ang)],
           fill=TERRACOTA, width=5)
    d.ellipse([cx - 7, cy - 7, cx + 7, cy + 7], fill=AZUL)
    d.pieslice([cx - 66, cy + 58, cx + 66, cy + 92], 0, 180, fill=AZUL)


def cena(progresso=1.0):
    img = Image.new("RGB", (LARG, ALT), MADEIRA)
    d = ImageDraw.Draw(img)
    for x in range(0, LARG, 122):  # tábuas do tampo
        d.line([x, 0, x, ALT], fill=MADEIRA_ESCURA, width=3)
    # placa
    d.rectangle([28, 22, 470, 96], fill=PAPEL, outline=MADEIRA_ESCURA, width=3)
    d.rectangle([34, 28, 464, 90], outline=MADEIRA_ESCURA, width=1)
    d.text((48, 36), "ARA 632 · Ponte de Entregas", font=fonte(25, True), fill=TINTA)
    d.text((48, 68), "balcão de expedição — sem digitação", font=fonte(14), fill=CINZA)
    # balança com caixa em cima
    balanca(d, 120, 235, 0.25 + 0.55 * progresso)
    caixa_papelao(d, 74, 128, 92, 62)
    d.text((52, 330), "peso faturado", font=fonte(13, True), fill=PAPEL)
    d.text((52, 350), "46,188 kg", font=fonte(16, True), fill=PAPEL)
    # caixa grande ao fundo
    caixa_papelao(d, 596, 30, 190, 118)
    # etiquetas na fila (aparecem com o progresso)
    visiveis = max(1, round(len(ETIQUETAS) * progresso))
    carimbos = []
    for i, (t, c, l1, l2) in enumerate(ETIQUETAS[:visiveis]):
        x, y = 262 + (i % 2) * 272, 128 + (i // 2) * 128
        if i == 2:
            x = 262
        camada, pos = etiqueta(d, x, y, t, c, l1, l2)
        if camada:
            carimbos.append((camada, pos))
    for camada, pos in carimbos:
        img.paste(camada, pos, camada)
    d = ImageDraw.Draw(img)
    # faixa-resumo no rodapé do balcão
    d.rectangle([28, 404, 792, 438], fill=PAPEL, outline=MADEIRA_ESCURA, width=2)
    d.text((44, 412), "fila de postagem: 5 remessas · custo total R$ 323,12 · "
                      "1 rejeitado (CEP inválido)", font=fonte(15, True), fill=TINTA)
    return img


def main():
    assets = os.path.join(RAIZ, "assets")
    os.makedirs(assets, exist_ok=True)
    cena(1.0).save(os.path.join(assets, "print.png"))
    quadros = [cena(p / 11) for p in range(12)]
    quadros += [cena(1.0)] * 4
    quadros[0].save(os.path.join(assets, "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=220, loop=0)
    print("assets gerados: print.png, demo.gif")


if __name__ == "__main__":
    main()
