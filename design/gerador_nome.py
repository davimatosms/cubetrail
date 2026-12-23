"""Gera o logo horizontal (ícone + nome em curvas). Requer fonttools e uharfbuzz.
Uso: python3 gerador_nome.py PASTA_DAS_FONTES  (Fredoka.ttf, Nunito.ttf, Urbanist.ttf, todas OFL)"""
import os, re, sys
import uharfbuzz as hb
from fontTools.ttLib import TTFont
from fontTools.varLib.instancer import instantiateVariableFont
from fontTools.pens.svgPathPen import SVGPathPen
from fontTools.pens.transformPen import TransformPen
from fontTools.pens.boundsPen import BoundsPen
AQUI = os.path.dirname(os.path.abspath(__file__))
OUT = os.path.join(AQUI, "marca", "nome")
W, H, LADO, X0 = 1760, 480, 320, 80


def letras(fonte, peso, cap, x, meio, aperto):
    """Devolve [(letra, path)] e o x final; caixa alta com altura cap, centrada em meio."""
    ft = TTFont(fonte)
    eixos = {a.axisTag: a.defaultValue for a in ft["fvar"].axes}
    eixos["wght"] = peso
    ft = instantiateVariableFont(ft, eixos)
    tmp = fonte + ".inst"
    ft.save(tmp)
    f = hb.Font(hb.Face(hb.Blob.from_file_path(tmp)))
    buf = hb.Buffer(); buf.add_str("CubeTrail"); buf.guess_segment_properties()
    hb.shape(f, buf, {"kern": True, "liga": False})
    os.remove(tmp)
    gs, nomes = ft.getGlyphSet(), ft.getGlyphOrder()
    bp = BoundsPen(gs); gs["T"].draw(bp)
    e = cap / bp.bounds[3]
    base, saida = meio + cap / 2, []
    assert len(buf.glyph_infos) == 9
    for ch, i, p in zip("CubeTrail", buf.glyph_infos, buf.glyph_positions):
        pen = SVGPathPen(gs, lambda v: f"{v:.2f}")
        gs[nomes[i.codepoint]].draw(TransformPen(pen, (e, 0, 0, -e, x + p.x_offset * e, base)))
        saida.append((ch, pen.getCommands()))
        x += p.x_advance * e + aperto + (10 if len(saida) == 4 else 0)  # respiro entre "e" e "T"
    return saida, x


def lockup(fonte, peso, cap, aperto, escuro):
    ic = open(os.path.join(AQUI, "marca", "cubetrail-icone.svg")).read()
    defs = re.search(r"<defs>(.*?)</defs>", ic, re.S).group(1)
    corpo = ic[ic.index("</defs>") + 7:ic.rindex("</svg>")]
    ls, fim = letras(fonte, peso, cap, X0 + LADO + 64, H / 2, aperto)
    c1, c2 = ("#FFFFFF", "#7CCFFF") if escuro else ("#1E1A94", "#2C78F0")
    s = f'<rect id="fundo" width="{W}" height="{H}" fill="{"#0B1033" if escuro else "#FFFFFF"}"/>'
    s += f'<g id="simbolo" transform="translate({X0} {(H-LADO)/2}) scale({LADO/1024})">{corpo}</g><g id="nome">'
    s += "".join(f'<path id="letra-{n}-{ch}" d="{d}" fill="{c1 if n < 4 else c2}"/>' for n, (ch, d) in enumerate(ls))
    print(os.path.basename(fonte), "fim x =", round(fim))
    assert fim < W - 40
    return f'<svg xmlns="http://www.w3.org/2000/svg" width="{W}" height="{H}" viewBox="0 0 {W} {H}"><defs>{defs}</defs>{s}</g></svg>'


if __name__ == "__main__":
    for esc in (False, True):  # versão oficial: Nunito
        open(f'{AQUI}/marca/cubetrail-logo-{"escuro" if esc else "claro"}.svg', "w").write(lockup(os.path.join(sys.argv[1], "Nunito.ttf"), 900, 172, -4, esc))
    os.makedirs(OUT, exist_ok=True)
    for n, f, peso, cap, ap in (("n1-fredoka", "Fredoka", 600, 172, 0), ("n2-nunito", "Nunito", 900, 172, -4), ("n3-urbanist", "Urbanist", 800, 172, -3)):
        for esc in (False, True):
            open(f'{OUT}/{n}-{"escuro" if esc else "claro"}.svg', "w").write(lockup(os.path.join(sys.argv[1], f + ".ttf"), peso, cap, ap, esc))
