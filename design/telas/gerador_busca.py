"""Gera a busca (V2-06), aberta com Cmd+K sobre a conversa. 1440x900. Uso: python3 gerador_busca.py"""
from gerador_conversa_v2 import t, r, traco, icone, mascote, lateral, tela, TEXTO, FRACO
X, L = 420, 640


def tecla(x, y, txt, w=30):
    return r(x - w, y - 15, w, 22, "#262626", 6, nome="tecla") + t(x - w / 2, y, txt, 12, FRACO, 500, anc="middle")


def linha(y, ag, titulo, nota, destaque=None, ativa=False):
    s = r(X + 8, y, L - 16, 56, "#242424", 12, nome="ativa") if ativa else ""
    s += mascote(ag, X + 20, y + 10, 36) + t(X + 70, y + 25, titulo, 14, TEXTO, 500)
    if destaque:
        antes, forte, depois = destaque
        w = lambda txt: len(txt) * 6.4
        s += t(X + 70, y + 44, antes, 13, FRACO) + t(X + 70 + w(antes), y + 44, forte, 13, TEXTO, 600) + t(X + 74 + w(antes) + w(forte), y + 44, depois, 13, FRACO)
    else:
        s += t(X + 70, y + 44, nota, 13, FRACO)
    return s + (t(X + L - 24, y + 25, nota, 12, FRACO, anc="end") if destaque else "")


def busca():
    s = r(252, 8, 1180, 884, "#0E0E0E", 16, nome="painel") + f'<rect id="fundo" width="1440" height="900" fill="#000000" fill-opacity="0.7"/>'
    s += r(X, 120, L, 612, "#141414", 20, "#2A2A2A", nome="janela") + icone("ui-search", X + 24, 144, 20, FRACO) + t(X + 58, 160, "login", 16) + r(X + 98, 146, 2, 18, "#F2F2F2", nome="cursor")
    s += r(X, 188, L, 1, "#262626", nome="divisa") + t(X + 24, 216, "Agents", 12, FRACO, 500) + linha(226, "devops", "DevOps", "Runs tests, builds and releases", ativa=True)
    s += t(X + 24, 312, "Conversations", 12, FRACO, 500) + linha(322, "coder", "Login screen", "Coder") + linha(378, "arquiteto", "Plan the login flow", "Architect")
    s += t(X + 24, 464, "Messages", 12, FRACO, 500) + linha(474, "coder", "Login screen", "Today, 14:32", ("The ", "login", "button lost its padding in the last change"))
    s += linha(530, "revisor", "Review before release", "Yesterday", ("Tests for ", "login", "are missing the empty password case"))
    s += linha(586, "coder", "Fix the session", "Dec 20", ("After ", "login,", "the token was saved twice"))
    s += r(X, 676, L, 1, "#262626", nome="divisa-2")
    for x, k, txt, w in ((X + 24, "↵", "Open", 24), (X + 110, "⌘K", "Search", 32), (X + 212, "⇧⌘O", "New conversation", 46), (X + 392, "⌘,", "Settings", 28)):
        s += tecla(x + w, 709, k, w) + t(x + w + 8, 709, txt, 12, FRACO)
    return s


if __name__ == "__main__":
    tela("busca.svg", ("Lateral", lateral("coder")), ("Busca", busca()))
