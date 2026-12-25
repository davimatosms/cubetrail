"""Gera a biblioteca (V2-24): os cartões na conversa, a prévia ao lado e a lista de arquivos. 1440x900.
Uso: python3 gerador_biblioteca.py"""
from gerador_conversa_v2 import t, r, traco, mascote, tela, TEXTO, FRACO, VERDE
from gerador_permissoes import botao


def folha(x, y, cor=FRACO):
    return traco(f"M{x} {y}h10l6 6v14h-16zM{x+10} {y}v6h6", cor, 1.8)


def arquivo(x, y, w, nome, nota, ativo=False):
    s = r(x, y, w, 60, "#242424" if ativo else "#181818", 14, "#5A5A5A" if ativo else "#2A2A2A", nome="cartao-arquivo")
    return s + folha(x + 18, y + 20) + t(x + 50, y + 27, nome, 14, TEXTO, 600) + t(x + 50, y + 46, nota, 12, FRACO)


def conversa():
    s = r(8, 8, 520, 440, "#0E0E0E", 16, nome="painel-conversa") + mascote("arquiteto", 244, 28, 48) + t(268, 100, "Architect", 15, TEXTO, 600, anc="middle")
    s += r(196, 122, 312, 40, "#1C66EE", 20, nome="balao-voce") + t(214, 147, "Write a report about our launch week", 14, "#FFFFFF")
    s += traco("M34 195l4 4 8 -9", VERDE, 2) + t(58, 200, "Wrote launch-report.md", 13, FRACO) + arquivo(28, 216, 300, "launch-report.md", "Markdown, 4 KB", True)
    s += traco("M34 305l4 4 8 -9", VERDE, 2) + t(58, 310, "Showed launch-report.pdf", 13, FRACO) + arquivo(28, 326, 300, "launch-report.pdf", "PDF, 82 KB")
    return s + t(28, 420, "The report is ready, with a PDF to send.", 14)


def previa():
    x, w = 540, 892
    s = r(x, 8, w, 440, "#0E0E0E", 16, nome="painel-previa") + t(x + 24, 46, "launch-report.md", 15, TEXTO, 600) + t(x + 160, 46, "Markdown, 4 KB", 13, FRACO)
    s += botao(x + w - 176, 24, 110, "Download") + traco(f"M{x+w-40} 35l12 12M{x+w-28} 35l-12 12", FRACO) + r(x, 70, w, 1, "#2A2A2A", nome="divisa")
    s += t(x + 48, 122, "Launch week", 24, TEXTO, 600) + t(x + 48, 158, "What shipped, what broke and what comes next.", 14) + t(x + 48, 208, "What shipped", 17, TEXTO, 600)
    for k, l in enumerate(("Installer for Mac", "Landing page in English", "Agent browser")):
        s += f'<circle id="item-{k}" cx="{x+54}" cy="{233+k*26}" r="2.5" fill="{FRACO}"/>' + t(x + 68, 238 + k * 26, l, 14)
    s += t(x + 48, 334, "What comes next", 17, TEXTO, 600) + t(x + 48, 362, "Signed app, then the first public version.", 14)
    return s + t(x + 48, 424, "HTML files open isolated: no scripts and no internet.", 13, FRACO)


def biblioteca():
    s = r(8, 460, 1424, 432, "#0E0E0E", 16, nome="painel-biblioteca") + t(48, 514, "Library", 26, TEXTO, 600) + t(48, 542, "Files your agents made, newest first.", 14, FRACO)
    itens = (("launch-report.md", "Markdown, 4 KB", "arquiteto", "Architect, today 14:30"), ("launch-report.pdf", "PDF, 82 KB", "arquiteto", "Architect, today 14:28"), ("sign-up.png", "Image, 210 KB", "coder", "Coder, today 11:02"),
             ("prices.html", "Web page, 12 KB", "coder", "Coder, yesterday"), ("test-results.txt", "Text, 3 KB", "revisor", "Reviewer, yesterday"), ("deploy-notes.md", "Markdown, 2 KB", "devops", "DevOps, Monday"))
    for k, (nome, nota, ag, quem) in enumerate(itens):
        x, y = 48 + (k % 3) * 452, 572 + (k // 3) * 148
        s += r(x, y, 436, 132, "#181818", 18, "#2A2A2A", nome="cartao") + r(x + 16, y + 16, 100, 100, "#242424", 12, nome="miniatura")
        s += (f'<path id="foto" d="M{x+28} {y+96}l22 -30 16 18 12 -12 26 24z" fill="#4C8DFF"/>' if nome.endswith("png") else folha(x + 58, y + 55, TEXTO))
        s += t(x + 134, y + 42, nome, 15, TEXTO, 600) + t(x + 134, y + 64, nota, 13, FRACO) + mascote(ag, x + 134, y + 84, 24) + t(x + 168, y + 101, quem, 13, FRACO)
    return s


if __name__ == "__main__":
    tela("biblioteca.svg", ("Conversa", conversa()), ("Previa", previa()), ("Biblioteca", biblioteca()))
