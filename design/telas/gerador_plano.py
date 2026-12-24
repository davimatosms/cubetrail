"""Gera o modo plano (V2-10) e as perguntas com opções (V2-14). 1440x900.
Uso: python3 gerador_plano.py"""
from gerador_conversa_v2 import t, r, mascote, tela, TEXTO, FRACO, ACAO
from gerador_anexos import compositor
from gerador_permissoes import botao


def cabecalho(x, w):
    s = r(x, 8, w, 884, "#0E0E0E", 16, nome="painel") + mascote("coder", x + w / 2 - 38, 32, 76) + t(x + w / 2, 130, "Coder", 15, TEXTO, 600, anc="middle")
    return s + t(x + w / 2, 152, "Waiting for your answer", 13, ACAO, 500, anc="middle")


def cartao(x, y, w, h, titulo):
    return r(x, y, w, h, "#181818", 20, "#2A2A2A", nome="cartao") + f'<circle id="aviso-{x}" cx="{x+24}" cy="{y+30}" r="4" fill="{ACAO}"/>' + t(x + 40, y + 35, titulo, 15, TEXTO, 600)


def plano():
    s = cabecalho(8, 712) + r(538, 184, 158, 42, "#1C66EE", 20, nome="balao-voce") + t(554, 210, "Fix the rounding", 14, "#FFFFFF")
    s += cartao(32, 246, 520, 336, "Can I follow this plan?") + r(48, 298, 488, 164, "#000000", 8, nome="plano")
    for k, (txt, peso) in enumerate((("Goal", 600), ("Round prices once, at the total.", 400), ("1. Change total() in cart.go", 400), ("2. Add a test with three items", 400), ("Check: go test ./...", 400))):
        s += t(64, 326 + k * 28, txt, 13, TEXTO, peso)
    s += r(48, 474, 488, 38, "#000000", 8, "#333333", nome="campo") + t(62, 498, "What should change? (optional)", 13, FRACO)
    s += botao(48, 528, 238, "Approve", True) + botao(298, 528, 238, "Reject")
    s += compositor(816, "", 32, 664) + r(84, 824, 54, 36, "#F2F2F2", 18, nome="modo-plano") + t(111, 847, "Plan", 13, "#111111", 600, anc="middle") + t(154, 847, "Message Coder", 14, FRACO)
    return s + t(32, 800, "While Plan is on, the agent only reads.", 13, FRACO)


def pergunta():
    x = 756
    s = cabecalho(732, 700) + cartao(x, 246, 520, 262, "How should prices be rounded?")
    for k, opcao in enumerate(("Half to even, as banks do", "Always up", "Keep the current rule")):
        s += r(x + 16, 300 + k * 48, 488, 40, "#2B2B2B", 20, nome="opcao") + t(x + 36, 325 + k * 48, opcao, 14, TEXTO, 600)
    s += r(x + 16, 448, 398, 40, "#000000", 8, "#333333", nome="campo") + t(x + 30, 473, "Another answer", 13, FRACO) + botao(x + 426, 448, 78, "Skip")
    return s + t(x, 536, "The person picks one, writes another answer or skips.", 13, FRACO) + compositor(816, "Message Coder", x, 652)


if __name__ == "__main__":
    tela("plano.svg", ("Plano", plano()), ("Pergunta", pergunta()))
