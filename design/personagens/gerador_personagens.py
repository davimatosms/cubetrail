"""Junta as três direções da equipe em personagens.svg. As imagens saem de
site/variacoes/cenas/c-personagens.js. Uso: python3 gerador_personagens.py"""
import base64, os
AQUI = os.path.dirname(os.path.abspath(__file__))
TINTA, FRACO = "#1B1740", "#5A5680"
LINHAS = [
    ("hoje", "Hoje", "Mesmo corpo e mesma expressão. Só o acessório muda.", ["Architect", "Coder", "Reviewer", "DevOps"]),
    ("silhuetas", "A · Silhuetas", "Cada um se reconhece pela sombra: alto, baixinho, redondo, largo.", ["Alto e calmo", "Pequeno e elétrico", "Redondo e atento", "Largo e firme", "Mestre da montanha"]),
    ("atitude", "B · Atitude", "Mesmo corpo, com expressão e pose próprias.", ["Pensa antes", "Comemora tudo", "Desconfia sempre", "Resolve e pisca", "Mestre: golpe no ar"]),
    ("expedicao", "C · Expedição", "Cada um leva o que usa no trabalho.", ["Mapa da rota", "Notebook e gorro", "Lupa e cachecol", "Ferramentas e lanterna", "Mestre: cajado de gelo"]),
]


def texto(x, y, conteudo, tamanho, cor=TINTA, peso=500, ancora="start"):
    return f'<text x="{x}" y="{y}" font-family="Inter" font-size="{tamanho}" font-weight="{peso}" fill="{cor}" text-anchor="{ancora}">{conteudo}</text>'


def imagem(nome):
    with open(os.path.join(AQUI, nome + ".jpg"), "rb") as arquivo:
        return "data:image/jpeg;base64," + base64.b64encode(arquivo.read()).decode()


corpo, y = texto(80, 118, "Pinguins com mais personalidade", 52, peso=700), 190
for nome, titulo, frase, rotulos in LINHAS:
    corpo += f'<g id="{nome}">' + texto(80, y + 30, titulo, 32, peso=700) + texto(80, y + 64, frase, 20, FRACO)
    corpo += f'<image x="80" y="{y + 90}" width="1800" height="470" href="{imagem(nome)}"/>'
    for i, rotulo in enumerate(rotulos):
        corpo += texto(round(980 + (i - (len(rotulos) - 1) / 2) * 316), y + 596, rotulo, 20, peso=600, ancora="middle")
    corpo += "</g>"
    y += 690
with open(os.path.join(AQUI, "personagens.svg"), "w") as arquivo:
    arquivo.write(f'<svg xmlns="http://www.w3.org/2000/svg" width="1960" height="{y}" viewBox="0 0 1960 {y}"><rect width="1960" height="{y}" fill="#FBF8FF"/>{corpo}</svg>')
