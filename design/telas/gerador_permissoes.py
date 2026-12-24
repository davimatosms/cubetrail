"""Gera as regras de permissão (V2-03): o cartão de aprovação e a lista em Settings. 1440x900.
Uso: python3 gerador_permissoes.py"""
from gerador_conversa_v2 import t, r, icone, mascote, tela, TEXTO, FRACO, ACAO, VERDE
from gerador_configuracoes import escolha
E, D, L = 40, 660, 740


def botao(x, y, w, txt, claro=False):
    return r(x, y, w, 40, "#F2F2F2" if claro else "#2B2B2B", 20, nome="botao") + t(x + w / 2, y + 25, txt, 14, "#111111" if claro else TEXTO, 600, anc="middle")


def aprovacao():
    s = r(8, 8, 600, 884, "#0E0E0E", 16, nome="painel") + t(E, 56, "Approval card", 13, FRACO, 500)
    s += r(E, 84, 536, 262, "#181818", 20, "#2A2A2A", nome="cartao") + f'<circle id="aviso" cx="64" cy="116" r="4" fill="{ACAO}"/>' + t(80, 121, "Can I run a command?", 15, TEXTO, 600)
    s += t(60, 152, "Command", 13, FRACO) + r(60, 162, 496, 34, "#000000", 8, nome="codigo") + t(72, 184, "npm test", 12, TEXTO, 400, "Menlo")
    s += t(60, 222, "Always allow covers only this command, for Coder.", 13, FRACO)
    s += botao(60, 244, 158, "Allow once", True) + botao(229, 244, 158, "Always allow") + botao(398, 244, 158, "Reject")
    s += t(60, 320, "Change or remove rules in Settings.", 12, FRACO)
    s += t(E, 396, "When it can never be automatic", 13, FRACO, 500)
    s += r(E, 416, 536, 196, "#181818", 20, "#2A2A2A", nome="cartao") + f'<circle id="aviso-2" cx="64" cy="448" r="4" fill="{ACAO}"/>' + t(80, 453, "Can I run a command?", 15, TEXTO, 600)
    s += t(60, 484, "Command", 13, FRACO) + r(60, 494, 496, 34, "#000000", 8, nome="codigo") + t(72, 516, "rm -rf dist", 12, TEXTO, 400, "Menlo")
    return s + botao(60, 552, 242, "Approve", True) + botao(314, 552, 242, "Reject")


def regras():
    s = r(620, 8, 812, 884, "#0E0E0E", 16, nome="painel") + t(D, 56, "Settings", 13, FRACO, 500) + t(D, 100, "Permission rules", 15, TEXTO, 600)
    linhas = (("coder", "npm test", "Coder can run without asking", True), ("coder", "npm run *", "Coder can run without asking", True),
              ("revisor", "github/create_issue", "Reviewer can use without asking", True), (None, "curl *", "No agent can run", False))
    s += r(D, 118, L, 66 * len(linhas) + 72, "#181818", 18, "#2A2A2A", nome="cartao")
    for k, (ag, padrao, nota, livre) in enumerate(linhas):
        y = 118 + 66 * k
        s += mascote(ag, D + 20, y + 15, 36) if ag else r(D + 20, y + 15, 36, 36, "#2B2B2B", 10, nome="selo") + icone("ui-settings-2", D + 28, y + 23, 20, TEXTO)
        s += t(D + 72, y + 29, padrao, 13, TEXTO, 500, "Menlo") + t(D + 72, y + 49, nota, 13, FRACO)
        s += t(D + L - 96, y + 38, "Allow" if livre else "Never", 13, VERDE if livre else "#FF7B7B", 600, anc="end") + t(D + L - 20, y + 38, "Remove", 13, FRACO, 500, anc="end")
        s += r(D + 20, y + 66, L - 40, 1, "#262626", nome="divisa")
    y = 118 + 66 * len(linhas) + 16
    s += escolha(D + 130, y + 3, "Never", 110) + escolha(D + 290, y + 3, "Every agent", 150)
    s += r(D + 300, y, 330, 40, "#0E0E0E", 12, "#333333", nome="campo") + t(D + 316, y + 25, "npm run *", 13, FRACO, 400, "Menlo") + botao(D + L - 100, y, 80, "Add")
    s += t(D, y + 88, "Never wins over allow. Deleting files, administrator commands and git push always ask.", 13, FRACO)
    return s + t(D, y + 108, "Use * for any text.", 13, FRACO)


if __name__ == "__main__":
    tela("permissoes.svg", ("Aprovacao", aprovacao()), ("Regras", regras()))
