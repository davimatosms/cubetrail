"""Gera a leitura da web (V2-21): o pedido, a resposta com fontes e a regra por site. 1440x900.
Uso: python3 gerador_web.py"""
from gerador_conversa_v2 import t, r, traco, mascote, tela, TEXTO, FRACO, ACAO, VERDE
from gerador_configuracoes import escolha
from gerador_permissoes import botao
AZUL = "#7FB2FF"


def conversa():
    s = r(8, 8, 784, 884, "#0E0E0E", 16, nome="painel") + mascote("arquiteto", 376, 40, 48) + t(400, 112, "Architect", 15, TEXTO, 600, anc="middle")
    s += r(424, 140, 336, 42, "#1C66EE", 20, nome="balao-voce") + t(444, 166, "Which Node version should we use now?", 14, "#FFFFFF")
    s += traco("M46 214l4 4 8 -9", VERDE, 2) + t(70, 219, "Searched the web for “node.js release schedule”", 13, FRACO)
    s += r(40, 240, 560, 208, "#181818", 20, "#2A2A2A", nome="cartao") + f'<circle id="aviso" cx="64" cy="272" r="4" fill="{ACAO}"/>' + t(80, 277, "Can I read a page?", 15, TEXTO, 600)
    s += t(60, 308, "Address", 13, FRACO) + r(60, 318, 520, 34, "#000000", 8, nome="codigo") + t(72, 340, "https://docs.example.org/releases", 12, TEXTO, 400, "Menlo")
    s += t(60, 376, "Always allow covers only this site, for this agent.", 13, FRACO)
    s += botao(60, 392, 166, "Approve", True) + botao(237, 392, 166, "Always allow") + botao(414, 392, 166, "Reject")
    s += t(40, 500, "After you approve", 13, FRACO, 500) + traco("M46 526l4 4 8 -9", VERDE, 2) + t(70, 531, "Read docs.example.org", 13, FRACO)
    s += r(40, 552, 560, 132, "#242424", 20, nome="balao-agente")
    s += t(60, 582, "Use the current long-term version. It gets fixes for the", 14) + t(60, 604, "longest time, and your project already runs on it.", 14)
    s += t(60, 640, "Sources", 13, FRACO, 500) + t(60, 663, "Release schedule, docs.example.org", 14, AZUL)
    return s


def regra():
    x, w = 804, 628
    s = r(x, 8, w, 884, "#0E0E0E", 16, nome="painel") + t(x + 32, 60, "Settings", 13, FRACO, 500) + t(x + 32, 104, "Permission rules", 15, TEXTO, 600)
    linhas = (("arquiteto", "docs.example.org", "Architect can read this site without asking", True), (None, "*.example.net", "No agent can read this site", False))
    s += r(x + 32, 122, w - 64, 66 * 2 + 124, "#181818", 18, "#2A2A2A", nome="cartao")
    for k, (ag, padrao, nota, livre) in enumerate(linhas):
        y = 122 + 66 * k
        s += (mascote(ag, x + 52, y + 15, 36) if ag else r(x + 52, y + 15, 36, 36, "#2B2B2B", 10, nome="selo"))
        s += t(x + 104, y + 29, padrao, 13, TEXTO, 500, "Menlo") + t(x + 104, y + 49, nota, 13, FRACO)
        s += t(x + w - 130, y + 38, "Allow" if livre else "Never", 13, VERDE if livre else "#FF7B7B", 600, anc="end") + t(x + w - 52, y + 38, "Remove", 13, FRACO, 500, anc="end")
        s += r(x + 52, y + 66, w - 104, 1, "#262626", nome="divisa")
    y = 122 + 132 + 16
    s += escolha(x + 162, y + 3, "Never", 110) + escolha(x + 302, y + 3, "Site", 130) + escolha(x + 472, y + 3, "Every agent", 150)
    s += r(x + 52, y + 50, w - 200, 40, "#0E0E0E", 12, "#333333", nome="campo") + t(x + 68, y + 75, "docs.example.com or *.example.com", 13, FRACO, 400, "Menlo") + botao(x + w - 132, y + 50, 80, "Add")
    s += t(x + 32, 412, "Agents never reach your internal network, even with a rule.", 13, FRACO)
    s += t(x + 32, 480, "Web search", 15, TEXTO, 600) + r(x + 32, 498, w - 64, 84, "#181818", 18, "#2A2A2A", nome="cartao")
    return s + t(x + 52, 532, "Uses your Claude or ChatGPT plan", 14, TEXTO, 500) + t(x + 52, 554, "Without a plan, agents still read the addresses you give them.", 13, FRACO)


if __name__ == "__main__":
    tela("web.svg", ("Conversa", conversa()), ("Regra", regra()))
