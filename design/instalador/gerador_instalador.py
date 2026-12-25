"""Gera a janela do instalador do Mac: os fundos (660x440, em 2x) e o mockup das duas direções, 1440x900.
Uso, na raiz do projeto: python3 design/instalador/gerador_instalador.py"""
import base64
import os
import subprocess
import sys

AQUI = os.path.dirname(os.path.abspath(__file__))
RAIZ = os.path.dirname(os.path.dirname(AQUI))
IMAGENS = os.path.join(RAIZ, "site/public/images")
sys.path.insert(0, os.path.join(RAIZ, "design/telas"))
from gerador_conversa_v2 import t, r, tela, TEXTO, FRACO  # noqa: E402

CHROME = "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"
L, A = 660, 440
APP, PASTA, TOPO = 170, 490, 112  # centros dos ícones e altura em que começam


def pinguim(nome, x, base, altura, quadro=0):
    return (f'<i style="position:absolute;left:{x}px;top:{base-altura}px;width:{altura}px;height:{altura}px;'
            f'background:url(file://{IMAGENS}/walk-{nome}.webp) -{quadro*altura}px 0/{11*altura}px {altura}px"></i>')


def fundo(nome, ceu, filtro, extra, frase):
    trilha = f'<svg style="position:absolute;inset:0" width="{L}" height="{A}" fill="none" stroke="#fff" stroke-width="5" stroke-linecap="round" stroke-linejoin="round"><path d="M252 178C292 142 356 142 396 172" stroke-dasharray="1 14"/><path d="M394 156.5L398 174 380 175"/></svg>'
    etiquetas = "".join(f'<i style="position:absolute;left:{c-60}px;top:232px;width:120px;height:26px;border-radius:13px;background:#a99fd8"></i>' for c in (APP, PASTA))
    html = f'''<meta charset="utf-8"><style>@font-face{{font-family:M;src:url(file://{RAIZ}/site/node_modules/@fontsource-variable/mona-sans/files/mona-sans-latin-wdth-normal.woff2);font-weight:200 900;font-stretch:75% 125%}}body{{margin:0;width:{L}px;height:{A}px;overflow:hidden;position:relative;background:{ceu}}}img{{position:absolute;left:0;width:100%}}</style>
<img src="file://{IMAGENS}/mountain.webp" style="bottom:20px;height:290px;object-fit:cover;object-position:50% 100%;{filtro}">
<img src="file://{IMAGENS}/snowfield.webp" style="bottom:0;height:150px;object-fit:cover;object-position:50% 100%;{filtro}">
<p style="position:absolute;inset:34px 0 auto;margin:0;text-align:center;color:#fff;font:650 26px M;font-stretch:112%;letter-spacing:-.6px">{frase}</p>{trilha}{etiquetas}{extra}'''
    pagina, saida = os.path.join(AQUI, ".fundo.html"), os.path.join(AQUI, nome)
    open(pagina, "w").write(html)
    subprocess.run([CHROME, "--headless", "--hide-scrollbars", "--allow-file-access-from-files", "--force-device-scale-factor=2",
                    f"--window-size={L},{A}", "--virtual-time-budget=4000", f"--screenshot={saida}", f"file://{pagina}"], check=True, capture_output=True)
    os.remove(pagina)
    return base64.b64encode(open(saida, "rb").read()).decode()


def janela(x, titulo, nota, png):
    icone = base64.b64encode(open(os.path.join(RAIZ, "design/marca/cubetrail-icone.png"), "rb").read()).decode()
    y = 190
    s = t(x, 110, titulo, 20, TEXTO, 600) + t(x, 138, nota, 14, FRACO)
    s += r(x, y - 32, L, A + 32, "#ECE8F8", 12, nome="janela")
    s += "".join(f'<circle cx="{x+18+k*20}" cy="{y-16}" r="6" fill="{cor}"/>' for k, cor in enumerate(("#E8786F", "#EBB95A", "#6FBF8B")))
    s += t(x + L / 2, y - 11, "CubeTrail", 13, "#1B1740", 600, anc="middle")
    s += f'<image id="fundo" x="{x}" y="{y}" width="{L}" height="{A}" href="data:image/png;base64,{png}"/>'
    s += f'<image id="app" x="{x+APP-56}" y="{y+TOPO}" width="112" height="112" href="data:image/png;base64,{icone}"/>'
    s += r(x + PASTA - 52, y + TOPO + 12, 46, 24, "#5A86E0", 8, nome="aba") + r(x + PASTA - 52, y + TOPO + 24, 104, 76, "#7BA4F2", 10, nome="pasta")
    for centro, nome in ((APP, "CubeTrail"), (PASTA, "Applications")):
        s += t(x + centro, y + 250, nome, 13, "#000000", 500, anc="middle")
    return s


if __name__ == "__main__":
    equipe = "".join(pinguim(n, x, 432, 118, q) for n, x, q in (("guide", 40, 0), ("devops", 152, 4), ("reviewer", 264, 8), ("coder", 376, 2), ("architect", 488, 6)))
    a = fundo("fundo-a.png", "linear-gradient(#584fb0,#a06fb8 45%,#ec9f98 85%)", "", equipe, "Drag CubeTrail to Applications")
    estrelas = "".join(f'<i style="position:absolute;left:{(k*197+31)%L}px;top:{(k*83+11)%190}px;width:{2+k%2}px;height:{2+k%2}px;border-radius:2px;background:#fff;opacity:{.45+k%3*.2:.2f}"></i>' for k in range(46) if not 26 < (k*83+11)%190 < 72)
    brilho = '<i style="position:absolute;left:210px;top:250px;width:240px;height:200px;background:radial-gradient(closest-side,rgb(255 196 120/.5),transparent)"></i>'
    b = fundo("fundo-b.png", "linear-gradient(#0d0c26,#252057 60%,#4b3f8c)", "filter:grayscale(1) sepia(1) hue-rotate(205deg) saturate(1.5) brightness(.5);", estrelas + brilho + pinguim("devops", 240, 436, 180), "Drag CubeTrail to Applications")
    tela("../instalador/instalador.svg", ("A", janela(40, "A. The climb", "The whole team walks to Applications.", a)), ("B", janela(740, "B. Night watch", "DevOps lights the way with the helmet lamp.", b)))
