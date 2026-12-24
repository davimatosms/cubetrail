"""Peças comuns das variações da landing page: imagens, títulos em curvas e textos editáveis."""
import base64, glob, io, os, re, sys
import uharfbuzz as hb
from fontTools.ttLib import TTFont
from PIL import Image, ImageDraw

AQUI = os.path.dirname(os.path.abspath(__file__))
sys.path[:0] = [os.path.join(AQUI, ".."), os.path.join(AQUI, "..", ".."), os.path.join(AQUI, "..", "..", "telas")]
from gerador_conversa_v2 import t, r, icone, nid  # noqa: E402
from gerador_landing import ICONE, ICONE_DEFS, APPS, COMANDOS, ler_marca  # noqa: E402

L = 1440
EIXOS = {"nunito": ("nunito-latin-wght-normal", {"wght": 800}), "nunito9": ("nunito-latin-wght-normal", {"wght": 900}),
         "inter": ("inter-latin-wght-normal", {"wght": 640}), "interl": ("inter-latin-wght-normal", {"wght": 380}),
         "fraunces": ("fraunces-latin-*-normal", {"wght": 560, "SOFT": 100}), "frauncesi": ("fraunces-latin-*-italic", {"wght": 480, "SOFT": 100}),
         "serifa": ("instrument-serif-latin-400-normal", {}), "serifai": ("instrument-serif-latin-400-italic", {})}
_fontes = {}


def fonte(nome):
    if nome not in _fontes:
        arq, eixos = EIXOS[nome]
        f = TTFont(glob.glob(os.path.join(AQUI, "fontes", arq + ".woff2"))[0]); f.flavor = None
        b = io.BytesIO(); f.save(b)
        h = hb.Font(hb.Face(b.getvalue()))
        h.set_variations(eixos)
        _fontes[nome] = h
    return _fontes[nome]


def curva(txt, nome, tam, espaco=0.0):
    """Texto vira contorno. Devolve o desenho com origem na linha de base e a largura."""
    f = fonte(nome); e = tam / f.face.upem
    b = hb.Buffer(); b.add_str(txt); b.guess_segment_properties(); hb.shape(f, b, {"kern": True})
    x, d = 0.0, []
    for g, p in zip(b.glyph_infos, b.glyph_positions):
        ox = x + p.x_offset * e
        c = lambda a, k: f"{ox + a * e:.2f} {-k * e:.2f}"  # noqa: E731
        pd = []
        fn = hb.DrawFuncs()
        fn.set_move_to_func(lambda X, Y, _: pd.append("M" + c(X, Y)))
        fn.set_line_to_func(lambda X, Y, _: pd.append("L" + c(X, Y)))
        fn.set_quadratic_to_func(lambda A, B, X, Y, _: pd.append("Q" + c(A, B) + " " + c(X, Y)))
        fn.set_cubic_to_func(lambda A, B, C, D, X, Y, _: pd.append("C" + c(A, B) + " " + c(C, D) + " " + c(X, Y)))
        fn.set_close_path_func(lambda _: pd.append("Z"))
        f.draw_glyph(g.codepoint, fn)
        d.append("".join(pd)); x += p.x_advance * e + espaco * tam
    return "".join(d), x - espaco * tam


def titulo(x, y, linhas, tam, cor="#FFFFFF", anc="start", altura=1.08, espaco=-0.025):
    """linhas: lista de linhas; cada linha é uma lista de (texto, fonte[, cor[, escala]])."""
    s = ""
    for i, linha in enumerate(linhas):
        partes, w = [], 0
        for p in linha:
            txt, nome = p[0], p[1]; k = p[2] if len(p) > 2 and p[2] else cor; esc = p[3] if len(p) > 3 else 1
            d, lw = curva(txt, nome, tam * esc, espaco if "serif" not in nome else -0.01)
            partes.append((d, w, k, txt)); w += lw
        x0 = x - (w / 2 if anc == "middle" else w if anc == "end" else 0)
        for d, dx, k, txt in partes:
            s += f'<path id="{nid("titulo-" + re.sub(r"[^a-z]+", "-", txt.lower()).strip("-")[:18])}" transform="translate({x0 + dx:.2f} {y + i * tam * altura:.2f})" d="{d}" fill="{k}"/>'
    return s


def larg(txt, tam, peso=400):
    return curva(txt, "inter" if peso >= 550 else "interl", tam)[1] * 1.015


def par(x, y, w, txt, tam=17, cor="#5B6785", alt=1.55, peso=400, anc="start"):
    """Parágrafo com quebra medida. Devolve o desenho e o y final."""
    linhas, atual = [], ""
    for p in txt.split():
        nova = (atual + " " + p).strip()
        if larg(nova, tam, peso) > w and atual:
            linhas.append(atual); atual = p
        else:
            atual = nova
    linhas.append(atual)
    return "".join(t(x, round(y + i * tam * alt, 1), l, tam, cor, peso, anc=anc) for i, l in enumerate(linhas)), y + len(linhas) * tam * alt


def img(nome, x, y, w, h=None, raio=0, corte=None, opaca=False, q=88):
    """Imagem de img/. corte: (x0, y0, x1, y1) em fração. raio em px finais."""
    im = Image.open(os.path.join(AQUI, "img", nome + ".png"))
    if corte:
        W, H = im.size; im = im.crop([round(a * b) for a, b in zip(corte, (W, H, W, H))])
    W, H = im.size
    h = h or round(w * H / W)
    if abs(W / H - w / h) > .01:  # cobre a caixa, sem deformar
        alvo = w / h
        if W / H > alvo: n = round(H * alvo); im = im.crop(((W - n) // 2, 0, (W - n) // 2 + n, H))
        else: n = round(W / alvo); im = im.crop((0, (H - n) // 2, W, (H - n) // 2 + n))
    e = min(1.5, im.size[0] / w); im = im.resize((round(w * e), round(h * e)), Image.LANCZOS)
    b = io.BytesIO()
    if raio:
        im = im.convert("RGBA"); m = Image.new("L", (im.size[0] * 3, im.size[1] * 3), 0)
        ImageDraw.Draw(m).rounded_rectangle((0, 0, m.size[0] - 1, m.size[1] - 1), raio * e * 3, fill=255)
        im.putalpha(Image.composite(im.getchannel("A"), Image.new("L", im.size, 0), m.resize(im.size, Image.LANCZOS)))
    if opaca and not raio: im.convert("RGB").save(b, "JPEG", quality=q); tipo = "jpeg"
    else: im.save(b, "PNG", optimize=True); tipo = "png"
    return f'<image id="{nid(nome)}" x="{x}" y="{y}" width="{w}" height="{h}" href="data:image/{tipo};base64,{base64.b64encode(b.getvalue()).decode()}"/>'


def pil(x, y, txt, fundo, cor, h=52, tam=16, px=28, borda=None, w=None):
    w = w or round(larg(txt, tam, 600) + px * 2)
    return r(x, y, w, h, fundo, h / 2, borda, nome="botao") + t(x + w / 2, y + h / 2 + tam * .355, txt, tam, cor, 600, anc="middle"), w


def dois(x, y, claro="#FFFFFF", escuro="#101A33", anc="start", fundo=None):
    """Os dois botões principais, iguais em todas as variações."""
    a, wa = pil(0, 0, "Ver no GitHub", claro, escuro); b, wb = pil(0, 0, "Como instalar", "#FFFFFF", claro)
    tot = wa + wb + 12; x0 = x - tot / 2 if anc == "middle" else x
    a, _ = pil(x0, y, "Ver no GitHub", claro, escuro)
    b = r(x0 + wa + 12, y, wb, 52, fundo or claro, 26, claro, .55 if fundo else .14, nome="botao") + t(x0 + wa + 12 + wb / 2, y + 31.7, "Como instalar", 16, claro, 600, anc="middle")
    return a + b


def logo(x, y, cor="#FFFFFF", cor2="#7CC4FF", l=40):
    m = f'<g id="{nid("logo-icone")}" transform="translate({x} {y}) scale({l/1024})">{ICONE}</g>'
    return m + titulo(x + l + 11, y + l * .72, [[("Cube", "nunito9", cor), ("Trail", "nunito9", cor2)]], l * .66, espaco=-.01)


def topo(cor="#FFFFFF", cor2="#7CC4FF", bt="#FFFFFF", btc="#101A33", y=30):
    s = logo(80, y, cor, cor2)
    for txt, x in (("Como funciona", 900), ("Sua IA", 1050), ("Seus dados", 1140)): s += t(x, y + 26, txt, 15, cor, 500)
    return s + pil(1360 - 100, y - 2, "GitHub", bt, btc, 44, 15, 24, w=100)[0]


def apps(x, y, l=60, v=16, cols=5, fundo="#FFFFFF"):
    s = ""
    for i, (a, cor) in enumerate(APPS):
        X, Y = x + (i % cols) * (l + v), y + (i // cols) * (l + v)
        s += r(X, Y, l, l, fundo, l * .28, nome="app") + icone("app-" + a, X + l * .23, Y + l * .23, l * .54, cor)
    return s


def terminal(x, y, w, fundo="#0B1020", cor="#E8EEFF", sinal="#7CC4FF"):
    s = r(x, y, w, 236, fundo, 22, nome="terminal")
    for i, k in enumerate(("#FF5F57", "#FEBC2E", "#28C840")): s += f'<circle id="{nid("ponto")}" cx="{x+28+i*20}" cy="{y+28}" r="6" fill="{k}"/>'
    for i, c in enumerate(COMANDOS): s += t(x + 28, y + 74 + i * 33, "$", 15, sinal, 400, "Menlo") + t(x + 50, y + 74 + i * 33, c, 15, cor, 400, "Menlo")
    return s


def degrade(nome, paradas, x2=0, y2=1):
    return f'<linearGradient id="{nome}" x1="0" y1="0" x2="{x2}" y2="{y2}">' + "".join(f'<stop offset="{o}" stop-color="{c}" stop-opacity="{a}"/>' for o, c, a in paradas) + "</linearGradient>"


def salva(nome, alt, corpo, defs="", fundo="#FFFFFF"):
    s = (f'<svg xmlns="http://www.w3.org/2000/svg" width="{L}" height="{alt}" viewBox="0 0 {L} {alt}"><defs>{ICONE_DEFS}{defs}</defs>'
         + r(0, 0, L, alt, fundo, nome="fundo") + corpo + "</svg>")
    open(os.path.join(AQUI, nome + ".svg"), "w").write(s); print(nome, alt, len(s) // 1024, "KB")
