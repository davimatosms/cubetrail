"""Exporta para site/public/imagens os mascotes, os ícones dos apps e o logo. Uso: python3 exporta_imagens.py"""
import os, re, shutil
from gerador_landing import AQUI, APPS, AGENTES, mascote, ler_marca

DESTINO = os.path.join(AQUI, "..", "..", "site", "public", "imagens")


def salva(nome, svg):
    open(os.path.join(DESTINO, nome + ".svg"), "w").write(svg)


if __name__ == "__main__":
    os.makedirs(DESTINO, exist_ok=True)
    for ag, (claro, escuro) in AGENTES.items():
        degrade = f'<linearGradient id="g{ag}" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="{claro}"/><stop offset="1" stop-color="{escuro}"/></linearGradient>'
        salva(ag, f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="-6 -6 112 112"><defs>{degrade}</defs>{mascote(ag, 0, 0, 100)}</svg>')
    for app, cor in APPS:
        svg = open(os.path.join(AQUI, "..", "telas", "icones", f"app-{app}.svg")).read()
        caminhos = "".join(f'<path d="{d}"/>' for d in re.findall(r'<path[^>]* d="([^"]+)"', svg))
        salva("app-" + app, f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="{cor}">{caminhos}</svg>')
    marca = os.path.join(AQUI, "..", "marca")
    shutil.copy(os.path.join(marca, "cubetrail-icone.svg"), os.path.join(DESTINO, "icone.svg"))
    defs, corpo = ler_marca("cubetrail-logo-escuro.svg")
    corpo = re.sub(r'<rect id="fundo" width="1760"[^>]*/>', "", corpo, count=1)
    salva("logo", f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="72 72 1508 336"><defs>{defs}</defs>{corpo}</svg>')
