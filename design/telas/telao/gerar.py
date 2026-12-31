"""Quadros-chave da seção do vídeo na landing page (V5-27). Uso: python3 gerar.py. Escreve os .svg nesta pasta.

As imagens vêm de `node faz.mjs telao q1 final 1`, em design/site/variacoes/cenas. Texto e botão ficam editáveis.
"""
import base64, pathlib

AQUI = pathlib.Path(__file__).parent
FONTE = 'font-family="Mona Sans, Inter, sans-serif"'
L, A = 1440, 810


def quadro(nome, imagem, extra=""):
    dado = base64.b64encode((AQUI / "img" / imagem).read_bytes()).decode()
    (AQUI / f"{nome}.svg").write_text(
        f'<svg xmlns="http://www.w3.org/2000/svg" width="{L}" height="{A}" viewBox="0 0 {L} {A}">'
        f'<image width="{L}" height="{A}" href="data:image/jpeg;base64,{dado}"/>{extra}</svg>')


TITULO = f'<text x="{L / 2}" y="132" text-anchor="middle" {FONTE} font-size="68" font-weight="600" letter-spacing="-2.7" fill="#ffffff">See the climb in 52 seconds.</text>'
BOTAO = (f'<rect x="612" y="712" width="216" height="56" rx="28" fill="#ffffff"/><path d="M640 730 v20 l17 -10 z" fill="#1b1740"/>'
         f'<text x="667" y="746.5" {FONTE} font-size="18" font-weight="600" fill="#1b1740">Play with sound</text>')
quadro("telao-1-espera", "q1.jpg", TITULO)
quadro("telao-2-corda", "q2.jpg")
quadro("telao-3-puxada", "q3.jpg")
quadro("telao-4-luz", "q4.jpg")
quadro("telao-5-video", "q5.jpg", BOTAO)
