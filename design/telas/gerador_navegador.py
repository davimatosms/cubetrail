"""Gera o navegador do agente (V2-23): os pedidos na conversa e a janela ao vivo. 1440x900.
Uso: python3 gerador_navegador.py"""
from gerador_conversa_v2 import t, r, traco, mascote, tela, TEXTO, FRACO, ACAO, VERDE
from gerador_permissoes import botao


def feito(y, txt):
    return traco(f"M46 {y-5}l4 4 8 -9", VERDE, 2) + t(70, y, txt, 13, FRACO)


def conversa():
    s = r(8, 8, 632, 884, "#0E0E0E", 16, nome="painel") + mascote("coder", 300, 36, 48) + t(324, 108, "Coder", 15, TEXTO, 600, anc="middle")
    s += r(250, 134, 358, 42, "#1C66EE", 20, nome="balao-voce") + t(270, 160, "Check if the sign-up form works", 14, "#FFFFFF")
    s += feito(210, "Opened app.example.com") + feito(238, "Typed in “Email”")
    s += r(40, 258, 568, 176, "#181818", 20, "#2A2A2A", nome="cartao") + f'<circle id="aviso" cx="64" cy="290" r="4" fill="{ACAO}"/>' + t(80, 295, "Can I click in the browser?", 15, TEXTO, 600)
    s += t(60, 326, "Button", 13, FRACO) + t(60, 348, "Create account", 14, TEXTO, 500) + t(200, 326, "Site", 13, FRACO) + t(200, 348, "app.example.com", 14, TEXTO, 500)
    s += botao(60, 376, 256, "Approve", True) + botao(328, 376, 260, "Reject")
    s += r(40, 454, 568, 160, "#181818", 20, "#2A2A2A", nome="cartao") + f'<circle id="aviso-2" cx="64" cy="486" r="4" fill="{ACAO}"/>' + t(80, 491, "Your turn in the browser", 15, TEXTO, 600)
    s += t(60, 522, "Sign in to app.example.com in the browser window.", 14, TEXTO) + t(60, 544, "The agent waits and does not see what you type.", 13, FRACO)
    s += botao(60, 560, 256, "I am done", True) + botao(328, 560, 260, "Skip")
    s += r(40, 762, 568, 40, "#0E0E0E", 14, "#2A2A2A", nome="barra-navegador") + f'<circle id="ao-vivo" cx="62" cy="782" r="4" fill="{VERDE}"/>'
    s += t(76, 787, "Browser open on app.example.com", 13, TEXTO) + t(504, 787, "Show", 13, FRACO, 500) + t(592, 787, "Close", 13, FRACO, 500, anc="end")
    return s + r(40, 816, 568, 54, "#181818", 27, "#2A2A2A", nome="campo") + t(64, 848, "Message Coder", 14, FRACO)


def janela():
    x, w = 660, 772
    s = r(x, 56, w, 640, "#F4F5F7", 14, nome="janela") + r(x, 56, w, 76, "#DADDE2", 14, nome="barra") + r(x, 112, w, 20, "#DADDE2", nome="barra-base")
    s += "".join(f'<circle id="janela-{k}" cx="{x+22+k*20}" cy="78" r="6" fill="{c}"/>' for k, c in enumerate(("#FF5F57", "#FEBC2E", "#28C840")))
    s += r(x + 96, 66, 190, 26, "#F4F5F7", 8, nome="aba") + t(x + 110, 84, "Sign up", 12, "#22262C", 500) + r(x + 20, 98, w - 40, 26, "#FFFFFF", 13, nome="endereco") + t(x + 36, 115, "app.example.com/sign-up", 12, "#22262C")
    s += r(x, 132, w, 34, "#FFE9D2", nome="faixa") + t(x + 20, 154, "Coder is using this window. It has its own profile, apart from your browser.", 12, "#6B3A08", 500)
    s += t(x + 236, 260, "Create your account", 24, "#22262C", 600)
    for k, (rot, val) in enumerate((("Email", "ana@example.com"), ("Name", "Ana"))):
        y = 296 + k * 84
        s += t(x + 236, y, rot, 13, "#5A626D", 500) + r(x + 236, y + 10, 300, 42, "#FFFFFF", 10, "#C5CAD2", nome="campo-site") + t(x + 252, y + 36, val, 14, "#22262C")
    s += r(x + 230, 470, 312, 56, "none", 14, "#FF9A42", nome="destaque") + r(x + 236, 476, 300, 44, "#22262C", 10, nome="botao-site") + t(x + 386, 503, "Create account", 14, "#FFFFFF", 600, anc="middle")
    return s + t(x, 730, "A normal Chrome window, which you can use at any time.", 13, FRACO)


if __name__ == "__main__":
    tela("navegador.svg", ("Conversa", conversa()), ("Janela", janela()))
