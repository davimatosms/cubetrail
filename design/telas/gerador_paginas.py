"""Gera as páginas (V2-25): relatórios que os agentes mantêm, no topo da biblioteca, com a leitura ao lado. 1440x900.
Uso: python3 gerador_paginas.py"""
from gerador_conversa_v2 import t, r, traco, mascote, tela, TEXTO, FRACO, VERDE
from gerador_biblioteca import folha
from gerador_permissoes import botao


def biblioteca():
    s = r(8, 8, 700, 884, "#0E0E0E", 16, nome="painel-biblioteca") + t(48, 62, "Library", 26, TEXTO, 600) + t(48, 90, "What your agents made, newest first.", 14, FRACO)
    s += t(48, 138, "Pages", 16, TEXTO, 600) + t(48, 160, "Reports that your agents keep up to date.", 13, FRACO)
    paginas = (("Weekly status", "arquiteto", "Architect, updated today 09:00", True), ("Open bugs", "revisor", "Reviewer, updated yesterday", False), ("Deploy checklist", "devops", "DevOps, updated Monday", False))
    for k, (nome, ag, quem, ativo) in enumerate(paginas):
        y = 180 + k * 84
        s += r(48, y, 620, 72, "#242424" if ativo else "#181818", 16, "#5A5A5A" if ativo else "#2A2A2A", nome="cartao-pagina")
        s += mascote(ag, 66, y + 20, 32) + t(114, y + 32, nome, 15, TEXTO, 600) + t(114, y + 53, quem, 13, FRACO)
    s += t(48, 468, "Files", 16, TEXTO, 600)
    for k, (nome, nota, quem) in enumerate((("launch-report.md", "Markdown, 4 KB", "Architect, today 14:30"), ("sign-up.png", "Image, 210 KB", "Coder, today 11:02"), ("prices.html", "Web page, 12 KB", "Coder, yesterday"))):
        y = 488 + k * 104
        s += r(48, y, 620, 92, "#181818", 16, "#2A2A2A", nome="cartao-arquivo") + r(62, y + 14, 64, 64, "#242424", 12, nome="miniatura") + folha(86, y + 35, TEXTO)
        s += t(144, y + 34, nome, 15, TEXTO, 600) + t(144, y + 54, nota, 13, FRACO) + t(144, y + 74, quem, 13, FRACO)
    return s


def pagina():
    x, w = 720, 712
    s = r(x, 8, w, 884, "#0E0E0E", 16, nome="painel-pagina") + t(x + 24, 42, "Weekly status", 15, TEXTO, 600) + t(x + 24, 62, "Updated today, 09:00", 13, FRACO)
    s += botao(x + w - 286, 24, 124, "Conversation") + botao(x + w - 152, 24, 88, "Delete") + traco(f"M{x+w-40} 35l12 12M{x+w-28} 35l-12 12", FRACO) + r(x, 78, w, 1, "#2A2A2A", nome="divisa")
    s += t(x + 48, 134, "Weekly status", 24, TEXTO, 600) + t(x + 48, 168, "Four tasks done, one waiting for you.", 14) + t(x + 48, 218, "Done", 17, TEXTO, 600)
    for k, l in enumerate(("Library with preview", "Agent browser", "Web search with sources", "Local apps")):
        s += traco(f"M{x+50} {243+k*28}l4 4 8 -9", VERDE, 2) + t(x + 74, 248 + k * 28, l, 14)
    return s + t(x + 48, 386, "Waiting for you", 17, TEXTO, 600) + t(x + 48, 414, "Choose the date of the first public version.", 14)


if __name__ == "__main__":
    tela("paginas.svg", ("Biblioteca", biblioteca()), ("Pagina", pagina()))
