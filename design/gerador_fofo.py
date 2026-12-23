"""Gera as 4 versões fofas (volume macio) do ícone CubeTrail em SVG. Uso: python3 gerador_fofo.py"""
import os
from gerador_realista import Icone
OUT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "fofo")
DOMO = "M-60 1240C-60 480 180 180 512 180C844 180 1084 480 1084 1240Z"
ROSTO = "M512 436C462 334 330 312 236 390C130 480 120 690 190 830C260 966 400 1030 512 1030C624 1030 764 966 834 830C904 690 894 480 788 390C694 312 562 334 512 436Z"
PRETO = dict(c=("#33415F", "#111728", "#070A14"), borda="#8DB8FF")
AZUL = dict(c=("#4E8DFF", "#2257E6", "#1236A8"), borda="#BFE0FF")


class Fofo(Icone):
    def blur(self, sd):
        self.n += 1
        i = f"f{self.k}{self.n}"
        self.defs.append(f'<filter id="{i}" x="-60%" y="-60%" width="220%" height="220%"><feGaussianBlur stdDeviation="{sd}"/></filter>')
        return f'filter="url(#{i})"'

    def clip(self, d):
        self.n += 1
        i = f"c{self.k}{self.n}"
        self.defs.append(f'<clipPath id="{i}"><path d="{d}"/></clipPath>')
        return f'clip-path="url(#{i})"'

    def macio(self, nome, d, fill, borda, larg, a=.9):
        """Forma com brilho interno desfocado na borda (o volume macio)."""
        return (f'<g id="{nome}" {self.clip(d)}><path id="{nome}-base" d="{d}" fill="{fill}"/>'
                f'<path id="{nome}-borda" d="{d}" fill="none" stroke="{borda}" stroke-opacity="{a}" stroke-width="{larg}" {self.blur(larg*.42)}/></g>')

    def olho(self, nome, x, y, estrela=False):
        s = f'<g id="{nome}" transform="translate({x} {y})">'
        s += f'<ellipse id="{nome}-base" cx="0" cy="0" rx="66" ry="90" fill="{self.g(0, -90, 0, 90, (0, "#05060A"), (.55, "#0C0F18"), (1, "#3A4766"))}"/>'
        s += f'<ellipse id="{nome}-reflexo" cx="0" cy="48" rx="40" ry="28" fill="{self.r(0, 54, 40, (0, "#7FB2FF", .75), (1, "#7FB2FF", 0))}"/>'
        s += f'<ellipse id="{nome}-brilho" cx="20" cy="-42" rx="23" ry="28" transform="rotate(-18 20 -42)" fill="{self.g(20, -70, 20, -14, (0, "#FFFFFF"), (1, "#DCE6F8"))}"/>'
        s += f'<circle id="{nome}-brilho2" cx="-24" cy="30" r="{13 if estrela else 9}" fill="#FFFFFF" fill-opacity="0.9"/>'
        return s + "</g>"

    def bico(self, aberto=False):
        cima = "M384 690C386 660 436 652 466 620C490 594 534 594 558 620C588 652 638 660 640 690C642 718 602 724 568 736C540 746 526 768 512 768C498 768 484 746 456 736C422 724 382 718 384 690Z"
        f = 842 if aberto else 806
        baixo = f"M416 706C434 {f-30} 474 {f} 512 {f}C550 {f} 590 {f-30} 608 706Z"
        s = f'<ellipse id="bico-sombra" cx="512" cy="{f-22}" rx="112" ry="34" fill="#4C6EA8" fill-opacity="0.45" {self.blur(18)}/>'
        s += self.macio("bico-baixo", baixo, self.g(512, 720, 512, f, (0, "#C93A00"), (.5, "#F45A00"), (1, "#FF8A1F")), "#FFB35C", 12, .8)
        if aberto:
            s += f'<g id="boca" {self.clip(baixo)}><path id="boca-fundo" d="M436 716C452 790 484 814 512 814C540 814 572 790 588 716Z" fill="#8E1E12"/><ellipse id="lingua" cx="512" cy="806" rx="44" ry="26" fill="#FF7C86"/></g>'
        s += f'<g id="bico-dobra" {self.clip(baixo)}><path id="bico-dobra-sombra" d="{cima}" transform="translate(0 12)" fill="#8A2400" fill-opacity="0.6" {self.blur(8)}/></g>'
        s += self.macio("bico-cima", cima, self.g(512, 600, 512, 768, (0, "#FFC23A"), (.45, "#FF9A14"), (1, "#FF7300")), "#FFD98A", 14, .85)
        s += f'<ellipse id="bico-brilho" cx="512" cy="640" rx="44" ry="15" fill="#FFFFFF" fill-opacity="0.75" {self.blur(8)}/>'
        for n, x, a in (("esq", 482, 24), ("dir", 542, -24)):
            s += f'<ellipse id="narina-{n}" cx="{x}" cy="678" rx="5" ry="10" transform="rotate({a} {x} 678)" fill="#B84A00" fill-opacity="0.8"/>'
        return s

    def pinguim(self, t, cor, aberto=False):
        a, b, c = cor["c"]
        s = f'<g id="pinguim" transform="{t}">'
        s += f'<path id="aura" d="{DOMO}" fill="{cor["borda"]}" fill-opacity="0.6" {self.blur(22)}/>'
        s += self.macio("corpo", DOMO, self.g(512, 180, 512, 900, (0, a), (.4, b), (1, c)), cor["borda"], 58)
        s += f'<ellipse id="corpo-brilho" cx="440" cy="262" rx="150" ry="34" transform="rotate(-10 440 262)" fill="#FFFFFF" fill-opacity="0.28" {self.blur(22)}/>'
        s += f'<path id="rosto-sombra" d="{ROSTO}" fill="#000617" fill-opacity="0.5" {self.blur(16)}/>'
        s += self.macio("rosto", ROSTO, self.g(512, 340, 512, 1030, (0, "#FFFFFF"), (.6, "#F3F8FF"), (1, "#C9DDFB")), "#A9C8F5", 44, .6)
        for n, x in (("esq", 250), ("dir", 774)):
            s += f'<ellipse id="bochecha-{n}" cx="{x}" cy="690" rx="62" ry="40" fill="#FF8FA8" fill-opacity="0.6" {self.blur(18)}/>'
        return s + self.olho("olho-esq", 350, 560, aberto) + self.olho("olho-dir", 674, 560, aberto) + self.bico(aberto) + "</g>"

    def gelo(self, cx, cy, w, giro=0):
        h, d = w*.56, w*1.02
        T, R, C, L = (0, -d/2-h), (w, -d/2), (0, -d/2+h), (-w, -d/2)
        dn = lambda q: (q[0], q[1]+d)
        p = lambda *q: "M" + "L".join(f"{a:.1f} {b:.1f}" for a, b in q)
        hexa, k, pts = [T, R, dn(R), dn(C), dn(L), L], .24, []
        for i, v in enumerate(hexa):
            u, z = hexa[i-1], hexa[(i+1) % 6]
            e = [v[j]+(u[j]-v[j])*k for j in (0, 1)]
            o = [v[j]+(z[j]-v[j])*k for j in (0, 1)]
            pts.append(f'{"L" if i else "M"}{e[0]:.1f} {e[1]:.1f}Q{v[0]:.1f} {v[1]:.1f} {o[0]:.1f} {o[1]:.1f}')
        H = "".join(pts) + "Z"
        s = f'<g id="gelo" transform="translate({cx} {cy}) rotate({giro})">'
        s += f'<path id="gelo-sombra" d="{H}" transform="translate(0 {w*.1})" fill="#0B2E73" fill-opacity="0.5" {self.blur(w*.11)}/>'
        s += f'<g id="gelo-corpo" {self.clip(H)}>'
        s += f'<path id="gelo-topo" d="{p(T,R,C,L)}Z" fill="{self.g(0, T[1], 0, C[1], (0, "#FFFFFF"), (1, "#B5EBFF"))}"/>'
        s += f'<path id="gelo-esq" d="{p(L,C,dn(C),dn(L))}Z" fill="{self.g(-w, -d/2, 0, d/2+h, (0, "#8FDCFF"), (1, "#3FAEFF"))}"/>'
        s += f'<path id="gelo-dir" d="{p(R,C,dn(C),dn(R))}Z" fill="{self.g(w, -d/2, 0, d/2+h, (0, "#4DB5FF"), (1, "#1C7DF2"))}"/>'
        s += f'<ellipse id="gelo-luz" cx="0" cy="{d/2+h*.5}" rx="{w*.75}" ry="{w*.32}" fill="#BDF3FF" fill-opacity="0.75" {self.blur(w*.14)}/>'
        ar = p(L, C, R) + p(C, dn(C))
        s += f'<path id="gelo-arestas-luz" d="{ar}" fill="none" stroke="#FFFFFF" stroke-opacity="0.8" stroke-width="{w*.13}" stroke-linejoin="round" {self.blur(w*.05)}/>'
        s += f'<path id="gelo-arestas" d="{ar}" fill="none" stroke="#FFFFFF" stroke-opacity="0.85" stroke-width="{w*.035}" stroke-linecap="round" stroke-linejoin="round"/>'
        s += f'<path id="gelo-borda" d="{H}" fill="none" stroke="#FFFFFF" stroke-opacity="0.95" stroke-width="{w*.12}" {self.blur(w*.045)}/></g>'
        s += f'<path id="gelo-reflexo" d="{p((-w*.74, -d*.2), (-w*.74, d*.12))}" fill="none" stroke="#FFFFFF" stroke-opacity="0.95" stroke-width="{w*.11}" stroke-linecap="round"/>'
        return s + "</g>"

    def asa(self, nome, t, cor):
        d = "M-150 70C-150 -20 -70 -76 30 -72C104 -68 158 -36 156 8C154 54 96 66 40 72C-30 82 -60 130 -104 134C-140 136 -150 110 -150 70Z"
        a, b, c = cor["c"]
        return (f'<g id="{nome}" transform="{t}"><path id="{nome}-sombra" d="{d}" transform="translate(0 14)" fill="#04102E" fill-opacity="0.45" {self.blur(12)}/>'
                + self.macio(nome+"-forma", d, self.g(0, -76, 0, 134, (0, a), (.5, b), (1, c)), cor["borda"], 20, .8) + "</g>")

    def fundo(self, *cores):
        return f'<rect id="fundo" width="1024" height="1024" fill="{self.g(512, 0, 512, 1024, *cores)}"/>'


CEU = ((0, "#00C6FF"), (.6, "#0080FF"), (1, "#0060F0"))


def f1():
    i = Fofo("h")
    return i.svg(i.fundo(*CEU) + i.pinguim("translate(-40 -60) rotate(-7 512 700)", PRETO) + i.gelo(744, 846, 146, 8)
                 + i.asa("asa", "translate(610 960) rotate(-14)", PRETO))


def f2():
    i = Fofo("i")
    return i.svg(i.fundo((0, "#B9F1FF"), (.55, "#4FC0FF"), (1, "#1E86FF")) + i.pinguim("translate(41 -84) scale(0.92)", PRETO) + i.gelo(512, 858, 146)
                 + i.asa("asa-esq", "translate(300 920) rotate(-6)", PRETO) + i.asa("asa-dir", "translate(724 920) scale(-1 1) rotate(-6)", PRETO))


def f3():
    i = Fofo("j")
    return i.svg(i.fundo((0, "#8B7BFF"), (.6, "#5B4DF5"), (1, "#3A2BD0")) + i.pinguim("translate(46 -112) scale(0.91)", PRETO) + i.gelo(512, 872, 236)
                 + i.asa("asa-esq", "translate(232 860) rotate(4) scale(0.9)", PRETO) + i.asa("asa-dir", "translate(792 860) scale(-1 1) rotate(4) scale(0.9)", PRETO))


def f4():
    i = Fofo("k")
    return i.svg(i.fundo((0, "#0B1440"), (.6, "#10246E"), (1, "#1B49C4")) + i.pinguim("translate(-40 -56) rotate(6 512 700)", AZUL, True) + i.gelo(752, 858, 144, -8)
                 + i.asa("asa", "translate(620 968) rotate(-14)", AZUL))


if __name__ == "__main__":
    os.makedirs(OUT, exist_ok=True)
    for n, fn in (("f1-inclinado", f1), ("f2-abraco", f2), ("f3-espiando", f3), ("f4-azul-sorrindo", f4)):
        open(f"{OUT}/{n}.svg", "w").write(fn())
