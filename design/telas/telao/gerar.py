"""Mockup da seção do vídeo na landing page (V5-27). Uso: python3 gerar.py. Escreve os .svg nesta pasta."""
import base64, pathlib

AQUI = pathlib.Path(__file__).parent
FONTE = 'font-family="Mona Sans, Inter, sans-serif"'


def imagem(nome, x, y, l, a, extra=""):
    tipo = "jpeg" if nome.endswith("jpg") else "png"
    dado = base64.b64encode((AQUI / "img" / nome).read_bytes()).decode()
    return f'<image x="{x}" y="{y}" width="{l}" height="{a}" preserveAspectRatio="none" {extra} href="data:image/{tipo};base64,{dado}"/>'


def poste(x, topo, base, l):
    return (f'<ellipse cx="{x + l}" cy="{base}" rx="{l * 2.6}" ry="{l * .55}" fill="#1b1740" opacity=".22"/>'
            f'<rect x="{x - l / 2}" y="{topo}" width="{l}" height="{base - topo}" rx="{l / 2}" fill="#6b4226"/>'
            f'<rect x="{x - l / 2}" y="{topo}" width="{l * .35}" height="{base - topo}" rx="{l * .17}" fill="#8f5c36"/>')


def tela(nome, L, A, titulo, telao, aberto, pose, mestre, chao, botao=None, corda_solta=None):
    """telao = (x, y, largura); aberto = 0 a 1; mestre = (x, tamanho); chao = altura dos pés."""
    x, y, l = telao
    alto = l * 9 / 16
    desce = max(alto * aberto, 10)
    e = l / 900
    lc = max(L, A * 1.92)
    s = [f'<svg xmlns="http://www.w3.org/2000/svg" width="{L}" height="{A}" viewBox="0 0 {L} {A}">',
         f'<defs><linearGradient id="ceu" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#584fb0"/><stop offset=".42" stop-color="#a06fb8"/><stop offset=".78" stop-color="#ec9f98"/></linearGradient>'
         f'<clipPath id="corte"><rect width="{L}" height="{A}"/></clipPath><clipPath id="pano"><rect x="{x}" y="{y}" width="{l}" height="{desce}"/></clipPath></defs>',
         f'<g clip-path="url(#corte)"><rect width="{L}" height="{A}" fill="url(#ceu)"/>',
         imagem("mountain.png", (L - lc) / 2, A - lc / 3, lc, lc / 3), imagem("snowfield.png", (L - lc) / 2, A - lc / 3, lc, lc / 3)]
    tam = titulo[0]
    for i, linha in enumerate(titulo[2:]):
        s.append(f'<text x="{L / 2}" y="{titulo[1] + i * tam * 1.05}" text-anchor="middle" {FONTE} font-size="{tam}" font-weight="600" letter-spacing="{-tam * .04}" fill="#ffffff">{linha}</text>')
    pe = max(chao - 70 * e, y + alto + 60 * e)
    s += [poste(x - 26 * e, y - 26 * e, pe, 18 * e), poste(x + l + 26 * e, y - 26 * e, pe, 18 * e)]
    # o pano: branco enquanto desce, com o vídeo quando chega embaixo
    s.append(f'<rect x="{x}" y="{y}" width="{l}" height="{desce}" fill="#f7f4ff"/>')
    if aberto >= 1:
        s.append(imagem("video.jpg", x, y, l, alto))
    else:
        s.append(f'<rect x="{x}" y="{y}" width="{l}" height="{min(desce, 26 * e)}" fill="#1b1740" opacity=".12"/>')
    s.append(f'<rect x="{x - 8 * e}" y="{y + desce - 3 * e}" width="{l + 16 * e}" height="{14 * e}" rx="{7 * e}" fill="#6b4226"/>')
    rolo = (44 - 16 * aberto) * e
    s += [f'<rect x="{x - 34 * e}" y="{y - rolo}" width="{l + 68 * e}" height="{rolo}" rx="{rolo / 2}" fill="#8a2340"/>',
          f'<rect x="{x - 34 * e}" y="{y - rolo}" width="{l + 68 * e}" height="{rolo * .3}" rx="{rolo * .15}" fill="#b23a5b"/>']
    # a corda sai da roldana, na ponta do rolo mais perto do Mestre
    mx, mt = mestre
    my = chao - mt * .862
    frac = {"alcanca": .889, "puxa": .845}.get(pose)
    rx = x + l + 52 * e if L < 600 else x - 52 * e
    cor, larg = "#e3b577", 14 / 760 * mt
    fim = (mx + frac * mt, my + 3) if frac else (rx + 4, corda_solta)
    s += [f'<path d="M{rx} {y - rolo / 2} L{fim[0]} {fim[1]}" stroke="{cor}" stroke-width="{larg}" stroke-linecap="round" fill="none"/>',
          f'<circle cx="{rx}" cy="{y - rolo / 2}" r="{max(17 * e, 8)}" fill="#f0c040"/><circle cx="{rx}" cy="{y - rolo / 2}" r="{max(6 * e, 3)}" fill="#6b4226"/>']
    s.append(f'<ellipse cx="{mx + mt * .52}" cy="{chao - mt * .012}" rx="{mt * .27}" ry="{mt * .035}" fill="#3b3080" opacity=".34"/>')
    s.append(imagem(f"mestre-{pose}.png", mx, my, mt, mt))
    if botao:
        texto, lb, ab, tb, toca = botao
        bx, by = x + l / 2 - lb / 2, y + alto - ab - 22 * max(e, .6)
        if toca:
            s.append(f'<rect x="{x}" y="{y}" width="{l}" height="{alto}" fill="#1b1740" opacity=".35"/>')
        s.append(f'<rect x="{bx}" y="{by}" width="{lb}" height="{ab}" rx="{ab / 2}" fill="#ffffff"/>')
        s.append(f'<path d="M{bx + ab * .5} {by + ab * .32} v{ab * .36} l{ab * .3} {-ab * .18} z" fill="#1b1740"/>')
        s.append(f'<text x="{bx + ab * .98}" y="{by + ab * .5 + tb * .35}" {FONTE} font-size="{tb}" font-weight="600" fill="#1b1740">{texto}</text>')
    s.append("</g></svg>")
    (AQUI / f"{nome}.svg").write_text("".join(s))


TITULO = (64, 112, "See the climb in 44 seconds.")
PC = dict(L=1440, A=900, titulo=TITULO, telao=(490, 214, 860), mestre=(20, 480), chao=838)
CEL = dict(L=390, A=844, titulo=(38, 112, "See the climb", "in 44 seconds."), telao=(24, 232, 326), chao=782)
tela("telao-1-fechado", aberto=0, pose="parado", corda_solta=600, **PC)
tela("telao-2-agarra", aberto=.12, pose="alcanca", **PC)
tela("telao-3-puxando", aberto=.58, pose="puxa", **PC)
tela("telao-4-video", aberto=1, pose="reverencia", corda_solta=640, botao=("Play with sound", 216, 56, 18, False), **PC)
tela("telao-5-sem-movimento", aberto=1, pose="parado", corda_solta=640, botao=("Play video", 170, 56, 18, True), **PC)
tela("telao-6-celular-puxando", aberto=.58, pose="puxa", mestre=(100, 320), **CEL)
tela("telao-7-celular-video", aberto=1, pose="reverencia", mestre=(60, 320), corda_solta=520, botao=("Play with sound", 164, 44, 15, False), **CEL)
