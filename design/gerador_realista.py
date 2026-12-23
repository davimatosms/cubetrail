"""Gera as 4 versões realistas do ícone CubeTrail em SVG. Uso: python3 gerador_realista.py"""
import os, random
OUT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "realista")
SQ = "M340 0H684C912 0 1024 112 1024 340V684C1024 912 912 1024 684 1024H340C112 1024 0 912 0 684V340C0 112 112 0 340 0Z"
SQB = "M340 5H684C909 5 1019 115 1019 340V684C1019 909 909 1019 684 1019H340C115 1019 5 909 5 684V340C5 115 115 5 340 5Z"


class Icone:
    def __init__(self, k):
        self.k, self.defs, self.n = k, [], 0

    def g(self, x1, y1, x2, y2, *stops):
        self.n += 1
        i = f"g{self.k}{self.n}"
        st = "".join(f'<stop offset="{o}" stop-color="{c}" stop-opacity="{a[0] if a else 1}"/>' for o, c, *a in stops)
        self.defs.append(f'<linearGradient id="{i}" gradientUnits="userSpaceOnUse" x1="{x1}" y1="{y1}" x2="{x2}" y2="{y2}">{st}</linearGradient>')
        return f"url(#{i})"

    def r(self, cx, cy, r, *stops):
        self.n += 1
        i = f"g{self.k}{self.n}"
        st = "".join(f'<stop offset="{o}" stop-color="{c}" stop-opacity="{a}"/>' for o, c, a in stops)
        self.defs.append(f'<radialGradient id="{i}" gradientUnits="userSpaceOnUse" cx="{cx}" cy="{cy}" r="{r}">{st}</radialGradient>')
        return f"url(#{i})"

    def luz(self, nome, cx, cy, r, cor, a):
        return f'<circle id="{nome}" cx="{cx}" cy="{cy}" r="{r}" fill="{self.r(cx, cy, r, (0, cor, a), (1, cor, 0))}"/>'

    def olho(self, nome, x, y, r, anel=None):
        s = f'<circle id="{nome}-anel" cx="{x}" cy="{y}" r="{r*1.42}" fill="{anel}"/>' if anel else ""
        s += f'<circle id="{nome}-iris" cx="{x}" cy="{y}" r="{r}" fill="{self.r(x, y+r*.4, r*1.2, (0, "#9A5B2B", 1), (1, "#2A150A", 1))}"/>'
        s += f'<circle id="{nome}-pupila" cx="{x}" cy="{y}" r="{r*.62}" fill="#030407"/>'
        return s + f'<circle id="{nome}-brilho" cx="{x+r*.32}" cy="{y-r*.38}" r="{r*.27}" fill="#FFFFFF"/>'

    def gelo(self, cx, cy, w):
        """Cubo isométrico: w = meia largura."""
        h, d = w * .54, w * 1.08
        T, R, C, L = (cx, cy-d/2-h), (cx+w, cy-d/2), (cx, cy-d/2+h), (cx-w, cy-d/2)
        p = lambda *q: "M" + "L".join(f"{a:.1f} {b:.1f}" for a, b in q)
        dn = lambda q: (q[0], q[1]+d)
        t = self.g(cx, T[1], cx, C[1], (0, "#FFFFFF"), (1, "#BDEBFF"))
        e = self.g(L[0], L[1], cx, cy+d/2+h, (0, "#B9EAFF"), (.55, "#6DC1F2"), (1, "#C6F0FF"))
        r = self.g(R[0], R[1], cx, cy+d/2+h, (0, "#7CCBF5"), (.5, "#2F86D6"), (1, "#8AD6FA"))
        s = f'<g id="gelo"><path id="gelo-sombra" d="{p(T,R,dn(R),dn(C),dn(L),L)}Z" fill="#0A1A33" stroke="#0A1A33" stroke-width="{w*.2}" stroke-linejoin="round" opacity="0.55"/>'
        for n, q, f in (("topo", (T,R,C,L), t), ("esq", (L,C,dn(C),dn(L)), e), ("dir", (R,C,dn(C),dn(R)), r)):
            s += f'<path id="gelo-{n}" d="{p(*q)}Z" fill="{f}" stroke="{f}" stroke-width="{w*.1}" stroke-linejoin="round"/>'
        s += f'<path id="gelo-arestas" d="{p(L,C,R)}{p(C,dn(C))}" fill="none" stroke="#FFFFFF" stroke-opacity="0.8" stroke-width="{w*.045}" stroke-linecap="round" stroke-linejoin="round"/>'
        s += f'<path id="gelo-trincas" d="{p((cx-w*.78,cy-d*.02),(cx-w*.5,cy+d*.24),(cx-w*.56,cy+d*.48))}{p((cx-w*.5,cy+d*.24),(cx-w*.24,cy+d*.26))}{p((cx+w*.72,cy+d*.02),(cx+w*.42,cy+d*.3),(cx+w*.48,cy+d*.5))}" fill="none" stroke="#FFFFFF" stroke-opacity="0.6" stroke-width="{w*.025}" stroke-linecap="round" stroke-linejoin="round"/>'
        rnd = random.Random(7)
        for i in range(12):
            u = rnd.choice((-1, 1)) * rnd.uniform(.15, .85)
            y = cy - d/2 + h*(1-abs(u)) + rnd.uniform(.15, .85)*d
            s += f'<circle id="bolha-{i}" cx="{cx+u*w:.1f}" cy="{y:.1f}" r="{rnd.uniform(.014,.04)*w:.1f}" fill="#FFFFFF" fill-opacity="0.55"/>'
        return s + "</g>"

    def penas(self, nome, x0, y0, x1, y1, n, cor, a, dx, dy, clip):
        rnd = random.Random(n)
        d = "".join(f"M{x:.0f} {y:.0f}l{dx*q:.0f} {dy*q:.0f}" for x, y, q in ((rnd.uniform(x0, x1), rnd.uniform(y0, y1), rnd.uniform(.6, 1.3)) for _ in range(n*3)))
        self.defs.append(f'<clipPath id="c{self.k}{nome}"><path d="{clip}"/></clipPath>')
        return f'<g id="{nome}" clip-path="url(#c{self.k}{nome})"><path id="{nome}-tracos" d="{d}" fill="none" stroke="{cor}" stroke-opacity="{a*.5:.2f}" stroke-width="4" stroke-linecap="round"/></g>'

    def svg(self, corpo):
        b = self.g(512, 0, 512, 1024, (0, "#FFFFFF", .8), (.5, "#FFFFFF", .1), (1, "#FFFFFF", .35))
        self.defs.append(f'<clipPath id="c{self.k}"><path d="{SQ}"/></clipPath>')
        return (f'<svg xmlns="http://www.w3.org/2000/svg" width="1024" height="1024" viewBox="0 0 1024 1024"><defs>{"".join(self.defs)}</defs>'
                f'<g id="icone" clip-path="url(#c{self.k})">{corpo}<path id="borda" d="{SQB}" fill="none" stroke="{b}" stroke-width="10"/></g></svg>')


COSTAS = "M-80 1100C-60 860 40 740 140 610C210 520 240 430 258 330L420 470C400 640 330 800 330 1100Z"
PEITO = "M240 470L650 400C680 540 850 680 880 1100H120Z"
CABECA = "M256 350C276 200 380 108 510 112C610 116 676 172 712 246C742 312 716 388 664 424C650 500 600 560 520 566C400 580 270 500 256 350Z"


def perfil(i, especie, noite=False):
    imp = especie == "imperador"
    s = f'<path id="peito" d="{PEITO}" fill="{i.g(560, 480, 640, 1000, (0, "#FFD65C" if imp else "#FFFFFF"), (.3, "#FFF6DC" if imp else "#F6FAFF"), (.65, "#F4F8FF"), (1, "#A9C0E4"))}"/>'
    s += i.penas("penas-peito", 380, 600, 860, 1024, 90, "#8FA8CF", .28, 6, 30, PEITO)
    s += f'<path id="costas" d="{COSTAS}" fill="{i.g(60, 700, 400, 800, (0, "#5C7391" if imp else "#1B2740"), (.6, "#26344D" if imp else "#0C1322"), (1, "#0B111D"))}"/>'
    s += i.penas("penas-costas", -40, 560, 380, 1024, 170, "#B4CBEA", .3, -8, 26, COSTAS)
    s += f'<path id="cabeca" d="{CABECA}" fill="{i.g(420, 110, 520, 570, (0, "#27324A"), (.35, "#0D121E"), (1, "#05070C"))}"/>'
    if imp:
        s += f'<path id="mancha" d="M372 330C316 366 296 460 330 552C372 652 500 690 640 640C520 622 446 548 440 450C438 384 414 316 372 330Z" fill="{i.g(370, 330, 560, 660, (0, "#FF8A00"), (.45, "#FFB81F"), (1, "#FFE58A"))}"/>'
        s += f'<path id="bico-baixo" d="M676 330C770 336 868 352 944 388C860 404 760 404 668 392Z" fill="#0A0D15"/>'
        s += f'<path id="bico-faixa" d="M690 356C770 356 850 366 912 385C840 392 760 390 686 380Z" fill="{i.g(690, 360, 912, 385, (0, "#FF5E3A"), (1, "#FF9F5A"))}"/>'
        s += f'<path id="bico-cima" d="M694 232C790 250 900 300 958 400C880 354 780 338 684 342Z" fill="{i.g(790, 240, 800, 350, (0, "#4A566E"), (.4, "#161C2A"), (1, "#07090F"))}"/>'
        s += i.olho("olho", 596, 262, 27, "#1E283B")
    else:
        s += f'<path id="bico-baixo" d="M680 334C730 338 772 350 802 374C764 390 716 394 672 386Z" fill="{i.g(680, 330, 800, 385, (0, "#4A1C14"), (1, "#1A0B09"))}"/>'
        s += f'<path id="bico-cima" d="M700 262C756 272 808 306 816 384C784 354 738 344 684 344Z" fill="{i.g(770, 245, 780, 350, (0, "#6B3226"), (.5, "#2E1410"), (1, "#120807"))}"/>'
        s += i.olho("olho", 590, 268, 34, "#FFFFFF")
    s += f'<g id="luz-cabeca" transform="translate(430 206) rotate(-24) scale(1 0.5)">{i.luz("reflexo", 0, 0, 130, "#A9CBFF", .42)}</g>'
    if noite:
        s += '<path id="contraluz" d="M-60 1040C-40 850 50 745 146 616C216 522 244 432 264 340C288 206 386 118 510 120C604 124 668 176 704 246C790 262 890 304 948 386" fill="none" stroke="#7FE3FF" stroke-width="11" stroke-linecap="round" stroke-linejoin="round" stroke-opacity="0.9"/>'
    return s


def asa_perfil(i):
    A = "M120 700C230 690 330 760 420 850C500 925 600 950 690 940C740 940 744 984 700 1004C570 1056 400 1040 270 960C170 896 90 800 120 700Z"
    return (f'<path id="asa-borda" d="{A}" fill="#DDE9FA" transform="translate(4 12)"/>'
            f'<path id="asa" d="{A}" fill="{i.g(200, 700, 420, 1030, (0, "#4B607F"), (.5, "#1C2840"), (1, "#0A0F1A"))}"/>'
            + i.penas("penas-asa", 110, 700, 720, 1040, 100, "#B4CBEA", .28, 22, 16, A))


def v1():
    i = Icone("a")
    f = f'<rect id="fundo" width="1024" height="1024" fill="{i.g(200, 0, 820, 1024, (0, "#D5F3FF"), (.45, "#67BDF8"), (1, "#1C5BE8"))}"/>' + i.luz("sol", 820, 160, 460, "#FFFFFF", .7)
    return i.svg(f + f'<g id="pinguim" transform="translate(-10 20)">{perfil(i, "imperador")}{i.gelo(640, 780, 172)}{asa_perfil(i)}</g>')


def v2():
    i = Icone("b")
    f = f'<rect id="fundo" width="1024" height="1024" fill="{i.g(512, 0, 512, 1024, (0, "#BFEBFF"), (.5, "#4DA8F5"), (1, "#1446C9"))}"/>' + i.luz("halo", 512, 330, 560, "#FFFFFF", .75)
    corpo = "M512 330C740 330 800 520 880 690C940 820 960 940 970 1100H54C64 940 84 820 144 690C224 520 284 330 512 330Z"
    peito = "M512 420C680 420 742 580 790 740C820 850 826 960 826 1100H198C198 960 204 850 234 740C282 580 344 420 512 420Z"
    cab = "M512 76C676 76 762 200 764 352C766 500 660 634 512 640C364 634 258 500 260 352C262 200 348 76 512 76Z"
    s = f'<path id="corpo" d="{corpo}" fill="{i.g(60, 700, 964, 700, (0, "#6C84A6"), (.25, "#1B2740"), (.75, "#141E33"), (1, "#4B6286"))}"/>'
    s += i.penas("penas-corpo", 60, 520, 970, 1024, 200, "#B4CBEA", .25, 0, 28, corpo)
    s += f'<path id="peito" d="{peito}" fill="{i.g(512, 560, 512, 1024, (0, "#FFCB3D"), (.28, "#FFF1C4"), (.6, "#F6FAFF"), (1, "#AFC5E8"))}"/>'
    s += i.penas("penas-peito", 210, 660, 820, 1024, 100, "#8FA8CF", .28, 0, 28, peito)
    s += f'<path id="cabeca" d="{cab}" fill="{i.g(512, 76, 512, 640, (0, "#2B3750"), (.35, "#0E1421"), (1, "#05070C"))}"/>'
    for n, t in (("esq", ""), ("dir", ' transform="matrix(-1 0 0 1 1024 0)"')):
        s += f'<path id="mancha-{n}"{t} d="M284 392C250 470 270 590 350 660C400 700 460 708 500 700C420 660 362 590 344 500C334 440 310 370 284 392Z" fill="{i.g(290, 390, 470, 700, (0, "#FF8A00"), (.5, "#FFB81F"), (1, "#FFE07A"))}"/>'
    s += i.olho("olho-esq", 386, 330, 32, "#263248") + i.olho("olho-dir", 638, 330, 32, "#263248")
    s += f'<path id="bico-lado" d="M446 372C430 440 470 540 512 588C554 540 594 440 578 372Z" fill="{i.g(512, 380, 512, 588, (0, "#FF5E3A"), (1, "#FF9F5A"))}"/>'
    s += f'<path id="bico" d="M512 318C556 322 584 356 574 400C562 470 536 540 512 596C488 540 462 470 450 400C440 356 468 322 512 318Z" fill="{i.g(450, 400, 574, 400, (0, "#0A0D15"), (.42, "#56647F"), (.6, "#1A2130"), (1, "#07090F"))}"/>'
    s += f'<g id="luz-cabeca" transform="translate(512 156) scale(1 0.45)">{i.luz("reflexo", 0, 0, 160, "#B9D6FF", .42)}</g>'
    s += i.gelo(512, 836, 168)
    asa = "M96 760C190 730 280 790 344 850C390 890 440 896 452 930C458 966 410 984 350 980C230 976 110 920 96 760Z"
    fa = i.g(150, 750, 300, 980, (0, "#4B607F"), (.5, "#1C2840"), (1, "#0A0F1A"))
    s += f'<path id="asa-esq" d="{asa}" fill="{fa}"/><path id="asa-dir" transform="matrix(-1 0 0 1 1024 0)" d="{asa}" fill="{fa}"/>'
    return i.svg(f + s)


def v3():
    i = Icone("c")
    f = f'<rect id="fundo" width="1024" height="1024" fill="{i.g(200, 0, 820, 1024, (0, "#F4FBFF"), (.5, "#BFE3FA"), (1, "#6FB4EC"))}"/>'
    return i.svg(f + f'<g id="pinguim" transform="matrix(-1.06 0 0 1.06 1040 -10)">{perfil(i, "adelia")}{i.gelo(650, 770, 172)}{asa_perfil(i)}</g>')


def v4():
    i = Icone("d")
    f = f'<rect id="fundo" width="1024" height="1024" fill="{i.g(300, 0, 700, 1024, (0, "#081029"), (.6, "#0C2A66"), (1, "#0E57B8"))}"/>' + i.luz("aurora", 860, 620, 560, "#35D6FF", .6)
    return i.svg(f + f'<g id="pinguim" transform="translate(-60 10) scale(1.06)">{perfil(i, "imperador", True)}{i.luz("brilho-gelo", 640, 780, 340, "#7FE9FF", .75)}{i.gelo(640, 780, 172)}{asa_perfil(i)}</g>')


if __name__ == "__main__":
    os.makedirs(OUT, exist_ok=True)
    for n, fn in (("v1-imperador-perfil", v1), ("v2-imperador-frente", v2), ("v3-adelia", v3), ("v4-imperador-noite", v4)):
        open(f"{OUT}/{n}.svg", "w").write(fn())
