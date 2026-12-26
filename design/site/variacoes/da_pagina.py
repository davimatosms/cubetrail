"""Transforma a captura da página pronta em SVG para o FigCraft: caixas, imagens e textos em curvas, cada um com nome.
Uso: python3 da_pagina.py captura.json saida.svg"""
import html, io, json, os, re, sys
import uharfbuzz as hb
from fontTools.ttLib import TTFont

AQUI = os.path.dirname(os.path.abspath(__file__))
MONA = os.path.join(AQUI, "../../../site/node_modules/@fontsource-variable/mona-sans/files/mona-sans-latin-wdth-normal.woff2")
_f = TTFont(MONA); _f.flavor = None; _b = io.BytesIO(); _f.save(_b); FACE = hb.Face(_b.getvalue())
_ids = {}


def nome(n):
    n = re.sub(r"[^A-Za-z0-9]+", "-", n).strip("-")[:40] or "item"
    _ids[n] = _ids.get(n, 0) + 1
    return n if _ids[n] == 1 else f"{n}-{_ids[n]}"


def cor(c):
    p = [float(v) for v in re.findall(r"[\d.]+", c)]
    return "#%02X%02X%02X" % tuple(round(v) for v in p[:3]), p[3] if len(p) > 3 else 1


def texto(i):
    k, op = cor(i["cor"]); f = hb.Font(FACE); f.set_variations({"wght": i["peso"], "wdth": i["larg"]})
    e = i["tam"] / FACE.upem; m = f.get_font_extents("ltr")
    base = i["y"] + (i["h"] - (m.ascender - m.descender) * e) / 2 + m.ascender * e
    if i["mono"]:
        return f'<text id="{nome(i["n"])}" x="{i["x"]:.2f}" y="{base:.2f}" font-family="Menlo" font-size="{i["tam"]}" fill="{k}" xml:space="preserve">{html.escape(i["txt"].rstrip())}</text>'
    b = hb.Buffer(); b.add_str(i["txt"].rstrip()); b.guess_segment_properties(); hb.shape(f, b, {"kern": True})
    x, d = i["x"], []
    for g, p in zip(b.glyph_infos, b.glyph_positions):
        ox, oy = x + p.x_offset * e, base - p.y_offset * e
        for c, a in contorno(f, g.codepoint):
            d.append(c + " ".join(f"{(v * e + ox) if n % 2 == 0 else (oy - v * e):.2f}" for n, v in enumerate(a)))
        x += p.x_advance * e + i["esp"]
    s = f'<path id="{nome(i["n"])}" d="{"".join(d)}" fill="{k}" fill-opacity="{op}"/>'
    if i["sub"]:
        s += f'<rect id="{nome("underline")}" x="{i["x"]:.2f}" y="{base + 3:.2f}" width="{x - i["x"]:.2f}" height="1.2" fill="{k}"/>'
    return s


def contorno(f, gid):
    o = []; fn = hb.DrawFuncs()
    fn.set_move_to_func(lambda x, y, _: o.append(("M", (x, y)))); fn.set_line_to_func(lambda x, y, _: o.append(("L", (x, y))))
    fn.set_quadratic_to_func(lambda a, b, x, y, _: o.append(("Q", (a, b, x, y))))
    fn.set_cubic_to_func(lambda a, b, c, d, x, y, _: o.append(("C", (a, b, c, d, x, y)))); fn.set_close_path_func(lambda _: o.append(("Z", ())))
    f.draw_glyph(gid, fn, None); return o


def caixa(i, extra):
    x, y, l, a = i["b"]
    if i.get("cantos"):
        p, q, r, s = i["cantos"]
        return (f'<path id="{nome(i["n"])}" d="M{x + p:.2f} {y:.2f}H{x + l - q:.2f}Q{x + l:.2f} {y:.2f} {x + l:.2f} {y + q:.2f}V{y + a - r:.2f}Q{x + l:.2f} {y + a:.2f} {x + l - r:.2f} {y + a:.2f}'
                f'H{x + s:.2f}Q{x:.2f} {y + a:.2f} {x:.2f} {y + a - s:.2f}V{y + p:.2f}Q{x:.2f} {y:.2f} {x + p:.2f} {y:.2f}Z" {extra}/>')
    return f'<rect id="{nome(i["n"])}" x="{x:.2f}" y="{y:.2f}" width="{l:.2f}" height="{a:.2f}" rx="{i["R"]:.2f}" {extra}/>'


def degrade(g, i, defs):
    ang = re.match(r"linear-gradient\((\d+)deg", g); paradas = re.findall(r"(rgba?\([^)]*\))\s*([\d.]+%)?", g); n = len(paradas); d = f"g{len(defs)}"
    st = "".join(f'<stop offset="{(float(p[:-1]) / 100 if p else k / (n - 1)):.3f}" stop-color="{cor(c)[0]}" stop-opacity="{cor(c)[1]}"/>' for k, (c, p) in enumerate(paradas))
    diag = ang and 100 < int(ang[1]) < 170
    defs.append(f'<linearGradient id="{d}" x1="0" y1="0" x2="{1 if diag else 0}" y2="1">{st}</linearGradient>')
    return f"url(#{d})"


P = json.load(open(sys.argv[1])); defs, s = [], []
for i in P["itens"]:
    if i["t"] == "txt": s.append(texto(i))
    elif i["t"] == "img":
        x, y, l, a = i["b"]; s.append(f'<image id="{nome(i["n"])}" x="{x:.2f}" y="{y:.2f}" width="{l:.2f}" height="{a:.2f}" preserveAspectRatio="none" href="{i["src"]}"/>')
    elif i["t"] == "svg":
        x, y, l, a = i["b"]; e = min(l / i["v"][0], a / i["v"][1]); s.append(f'<g id="{nome(i["n"])}" transform="translate({x:.2f} {y:.2f}) scale({e:.4f})">{i["html"]}</g>')
    elif i["t"] == "seta":
        x, y = i["b"][0] + 1, i["b"][1] + i["b"][3] / 2; s.append(f'<path id="{nome(i["n"])}" d="M{x} {y - 5}L{x + 8} {y}L{x} {y + 5}Z" fill="#FFFFFF"/>')
    elif i["t"] == "rect":
        if i.get("gr"): s.append(caixa(i, f'fill="{degrade(i["gr"], i, defs)}"'))
        else: k, o = cor(i["cor"]); s.append(caixa(i, f'fill="{k}" fill-opacity="{o}"'))
    else: s.append(caixa(i, f'fill="none" stroke="{cor(i["cor"])[0]}" stroke-width="{i["w"]}"'))
fundo = [c for c in P["fundo"].split("|")[::-1] if not c.endswith(", 0)")][0]
open(sys.argv[2], "w").write(f'<svg xmlns="http://www.w3.org/2000/svg" width="{P["l"]}" height="{P["a"]}" viewBox="0 0 {P["l"]} {P["a"]}"><defs>{"".join(defs)}</defs><rect id="page" width="{P["l"]}" height="{P["a"]}" fill="{cor(fundo)[0]}"/>{"".join(s)}</svg>')
print(P["l"], P["a"], len(s), "peças")
