"""Gera as 4 versões 'mascote congelado no gelo' do ícone CubeTrail em SVG. Uso: python3 gerador_congelado.py"""
import os
from gerador_realista import SQ
from gerador_fofo import Fofo, ROSTO
OUT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "congelado")
OLHO = "M0 -88C30 -88 48 -46 48 0C48 48 30 88 0 88C-26 88 -46 64 -46 42C-46 24 -12 20 -12 4C-12 -10 -48 -14 -48 -34C-48 -64 -28 -88 0 -88Z"
BICO = "M-66 -8C-52 -46 52 -46 66 -8C72 16 22 54 0 54C-22 54 -72 16 -66 -8Z"
CAPUZ = "M500 196C486 160 520 128 566 134C548 150 550 172 566 192C744 214 838 360 846 540C854 736 730 850 512 850C294 850 170 736 178 540C186 350 296 204 500 196Z"
CORPO = "M512 170C650 170 718 280 724 412C806 462 858 560 842 624C830 660 782 642 746 602C742 730 680 806 512 806C344 806 282 730 278 602C242 642 194 660 182 624C166 560 218 462 300 412C306 280 374 170 512 170Z"
BARRIGA = "M512 322C480 258 386 262 366 344C350 414 368 466 368 520C336 680 396 774 512 774C628 774 688 680 656 520C656 466 674 414 658 344C638 262 544 258 512 322Z"
URSO = "M300 350C240 330 210 250 266 210C326 168 394 208 406 262C472 238 552 238 618 262C630 208 698 168 758 210C814 250 784 330 724 350C802 420 838 510 828 604C812 754 690 822 512 822C334 822 212 754 196 604C186 510 222 420 300 350Z"


class Gelo(Fofo):
    def manchas(self):
        s = f'<rect id="fundo" width="1024" height="1024" fill="{self.g(300, 0, 720, 1024, (0, "#1E9BE8"), (.5, "#2C78F0"), (1, "#3F8DF5"))}"/>'
        for n, x, y, rx, ry, c, a in (("verde", 300, 170, 330, 120, "#8FE3D6", .75), ("ciano", 860, 200, 220, 220, "#0FB4F0", .9),
                                      ("anil", 230, 860, 330, 230, "#4A48EE", .95), ("azul", 860, 800, 230, 260, "#56B4FF", .8), ("fundo2", 90, 520, 130, 230, "#5A66F5", .7)):
            s += f'<ellipse id="mancha-{n}" cx="{x}" cy="{y}" rx="{rx}" ry="{ry}" fill="{c}" fill-opacity="{a}" {self.blur(80)}/>'
        return s

    def bloco(self, dentro):
        """O squircle inteiro é o bloco de gelo; o mascote fica entre o fundo e o vidro."""
        clip = self.clip(SQ)
        s = f'<g id="icone" {clip}>' + self.manchas() + dentro
        s += f'<g id="vidro"><path id="faixa-1" d="M-40 560L560 -40H730L-40 730Z" fill="#FFFFFF" fill-opacity="0.13"/><path id="faixa-2" d="M-40 800L800 -40H850L-40 850Z" fill="#FFFFFF" fill-opacity="0.1"/></g>'
        s += f'<path id="borda-funda" d="{SQ}" fill="none" stroke="#1238C8" stroke-opacity="0.45" stroke-width="150" {self.blur(26)}/>'
        s += f'<path id="borda-luz" d="{SQ}" fill="none" stroke="{self.g(0, 0, 1024, 1024, (0, "#E4F6FF"), (.45, "#5FC4FF"), (1, "#C9E6FF"))}" stroke-width="92" {self.blur(7)}/>'
        s += f'<path id="borda-fio" d="{SQ}" fill="none" stroke="#FFFFFF" stroke-opacity="0.9" stroke-width="16"/>'
        for n, x, y, r in ((1, 838, 842, 17), (2, 872, 796, 9), (3, 806, 884, 8), (4, 160, 236, 11), (5, 186, 204, 6)):
            s += f'<circle id="bolha-{n}" cx="{x}" cy="{y}" r="{r}" fill="#FFFFFF" fill-opacity="0.35" stroke="#FFFFFF" stroke-opacity="0.8" stroke-width="3"/>'
        return self.doc(s + "</g>")

    def doc(self, corpo):
        return f'<svg xmlns="http://www.w3.org/2000/svg" width="1024" height="1024" viewBox="0 0 1024 1024"><defs>{"".join(self.defs)}</defs>{corpo}</svg>'

    def relevo(self, nome, d, fill, borda="#FFFFFF", sombra=True, fio=20):
        s = f'<path id="{nome}-sombra" d="{d}" transform="translate(14 30)" fill="#1A1FA8" fill-opacity="0.55" {self.blur(26)}/>' if sombra else ""
        s += f'<g id="{nome}" {self.clip(d)}><path id="{nome}-base" d="{d}" fill="{fill}"/>'
        s += f'<path id="{nome}-luz" d="{d}" fill="none" stroke="{borda}" stroke-opacity="0.75" stroke-width="{fio*2.4}" {self.blur(fio*.7)}/>'
        return s + f'<path id="{nome}-fio" d="{d}" fill="none" stroke="{borda}" stroke-opacity="0.95" stroke-width="{fio}"/></g>'

    def branco(self, y0, y1):
        return self.g(480, y0, 540, y1, (0, "#FFFFFF"), (.45, "#EAF2FC"), (1, "#A9ACF0"))

    def anil(self, y0, y1):
        return self.g(480, y0, 540, y1, (0, "#3D55E8"), (.5, "#2A2FC4"), (1, "#1E1A94"))

    def recorte(self, nome, d, t):
        """Furo no relevo, com a parede interna clara do lado direito."""
        return (f'<g id="{nome}" transform="{t}"><path id="{nome}-aro" d="{d}" fill="#FFFFFF" stroke="#FFFFFF" stroke-width="20" stroke-linejoin="round"/>'
                f'<g id="{nome}-furo" {self.clip(d)}><path id="{nome}-parede" d="{d}" fill="#5CAEFF"/>'
                f'<path id="{nome}-fundo" d="{d}" transform="translate(-13 5)" fill="{self.g(0, -88, 0, 88, (0, "#2420A6"), (1, "#3A3FDB"))}"/></g></g>')

    def bico_gelado(self, t):
        """Laranja visto através do gelo: esfria para violeta azulado embaixo, com luz azul na borda."""
        s = f'<g id="bico" transform="{t}"><path id="bico-sombra" d="{BICO}" transform="translate(4 16)" fill="#3A3FC8" fill-opacity="0.55" {self.blur(11)}/>'
        s += self.relevo("bico-forma", BICO, self.g(-14, -40, 14, 56, (0, "#FFB057"), (.42, "#FF8A4A"), (.72, "#D9789A"), (1, "#6F7BFF")), "#BFE2FF", False, 7)
        return s + f'<ellipse id="bico-brilho" cx="-14" cy="-20" rx="28" ry="7" fill="#FFFFFF" fill-opacity="0.8" {self.blur(4)}/></g>'

    def bico(self, t, laranja):
        if laranja == "gelado":
            return self.bico_gelado(t)
        if not laranja:
            return self.recorte("bico", BICO, t)
        return (f'<g id="bico" transform="{t}"><path id="bico-sombra" d="{BICO}" transform="translate(4 16)" fill="#4A4FC0" fill-opacity="0.5" {self.blur(10)}/>'
                + self.relevo("bico-forma", BICO, self.g(0, -40, 0, 54, (0, "#FFC64A"), (1, "#FF7A1A")), "#FFE6B0", False, 8) + "</g>")

    def cabeca(self, laranja):
        s = self.relevo("capuz", CAPUZ, self.anil(190, 850), "#8FC4FF")
        s += f'<g id="rosto-grupo" transform="translate(133 42) scale(0.74)">{self.relevo("rosto", ROSTO, self.branco(340, 1030), fio=22)}</g>'
        s += self.recorte("olho-esq", OLHO, "translate(406 498)") + self.recorte("olho-dir", OLHO, "translate(618 498)")
        return s + self.bico("translate(512 650)", laranja)


def g1(bico=False, k="m"):
    i = Gelo(k)
    return i.bloco(f'<g id="mascote" transform="translate(26 30) rotate(-5 512 512) scale(0.95)">{i.cabeca(bico)}</g>')


def g2():
    i = Gelo("n")
    s = ""
    for n, x in (("esq", 424), ("dir", 600)):
        pe = f"M{x-72} 816C{x-72} 776 {x-36} 768 {x} 768C{x+36} 768 {x+72} 776 {x+72} 816C{x+72} 846 {x+36} 850 {x} 850C{x-36} 850 {x-72} 846 {x-72} 816Z"
        s += i.relevo("pe-"+n, pe, i.g(x, 770, x, 850, (0, "#FFC64A"), (1, "#FF7A1A")), "#FFE6B0", True, 8)
    s += i.relevo("corpo", CORPO, i.anil(170, 806), "#8FC4FF") + i.relevo("barriga", BARRIGA, i.branco(270, 774), fio=16)
    s += i.recorte("olho-esq", OLHO, "translate(442 402) scale(0.62)") + i.recorte("olho-dir", OLHO, "translate(582 402) scale(0.62)")
    return i.bloco(f'<g id="mascote" transform="translate(0 6) rotate(-9 512 512)">{s}{i.bico("translate(512 500) scale(0.78)", True)}</g>')


def g3():
    i = Gelo("p")
    s = i.relevo("urso", URSO, i.branco(200, 822)) + i.recorte("olho-esq", OLHO, "translate(406 492)") + i.recorte("olho-dir", OLHO, "translate(618 492)")
    return i.bloco(f'<g id="mascote" transform="rotate(-5 512 512)">{s}{i.recorte("focinho", BICO, "translate(512 654) scale(0.8)")}</g>')


def g4():
    i = Gelo("q")
    w, h, d, cx, cy = 430, 236, 456, 512, 500
    T, R, C, L = (cx, cy-d/2-h), (cx+w, cy-d/2), (cx, cy-d/2+h), (cx-w, cy-d/2)
    dn = lambda q: (q[0], q[1]+d)
    p = lambda *q: "M" + "L".join(f"{a:.1f} {b:.1f}" for a, b in q)
    hexa, k, H = [T, R, dn(R), dn(C), dn(L), L], .2, ""
    for n, v in enumerate(hexa):
        u, z = hexa[n-1], hexa[(n+1) % 6]
        e, o = ([v[j]+(q[j]-v[j])*k for j in (0, 1)] for q in (u, z))
        H += f'{"L" if n else "M"}{e[0]:.1f} {e[1]:.1f}Q{v[0]:.1f} {v[1]:.1f} {o[0]:.1f} {o[1]:.1f}'
    H += "Z"
    s = f'<g id="cubo" {i.clip(H)}>{i.manchas()}'
    s += f'<path id="face-topo" d="{p(T,R,C,L)}Z" fill="#E6FAFF" fill-opacity="0.5"/><path id="face-dir" d="{p(R,C,dn(C),dn(R))}Z" fill="#1A2FC8" fill-opacity="0.32"/>'
    ar = p(L, C, R) + p(C, dn(C))
    s += f'<path id="arestas-luz" d="{ar}" fill="none" stroke="#D8F3FF" stroke-opacity="0.8" stroke-width="40" stroke-linejoin="round" {i.blur(12)}/>'
    s += f'<path id="arestas" d="{ar}" fill="none" stroke="#FFFFFF" stroke-opacity="0.8" stroke-width="10" stroke-linejoin="round"/>'
    s += f'<g id="mascote" transform="translate(154 178) scale(0.7)">{i.cabeca(True)}</g>'
    s += f'<g id="vidro"><path id="faixa-1" d="M60 700L700 60H820L60 820Z" fill="#FFFFFF" fill-opacity="0.15"/></g>'
    s += f'<path id="borda-luz" d="{H}" fill="none" stroke="{i.g(0, 0, 1024, 1024, (0, "#F0FBFF"), (.5, "#7CCFFF"), (1, "#C9E6FF"))}" stroke-width="64" {i.blur(7)}/>'
    s += f'<path id="borda-fio" d="{H}" fill="none" stroke="#FFFFFF" stroke-opacity="0.95" stroke-width="14"/></g>'
    return i.doc(s)


if __name__ == "__main__":
    os.makedirs(OUT, exist_ok=True)
    for n, fn in (("g1-pinguim-rosto", g1), ("g1b-bico-laranja-azulado", lambda: g1("gelado", "s")), ("g2-pinguim-corpo", g2), ("g3-urso", g3), ("g4-cubo-3d", g4)):
        open(f"{OUT}/{n}.svg", "w").write(fn())
