"""Gera os anexos (V2-05): escolher, enviar, avisar e soltar arquivos. 1440x900.
Uso: python3 gerador_anexos.py"""
from gerador_conversa_v2 import t, r, traco, mascote, tela, TEXTO, FRACO, ACAO


def imagem(x, y, w, h):
    s = r(x, y, w, h, "#23324F", 12, "#3A4A6B", nome="imagem") + r(x + w * .12, y + h * .16, w * .76, h * .14, "#3E5588", 4, nome="topo")
    return s + r(x + w * .12, y + h * .42, w * .5, h * .1, "#6C86C4", 3, nome="linha") + r(x + w * .12, y + h * .62, w * .34, h * .16, "#4DB5FF", 6, nome="botao")


def arquivo(x, y, nome, nota, fechar=True):
    s = r(x, y, 208, 56, "#1F1F1F", 12, "#2A2A2A", nome="arquivo") + traco(f"M{x+16} {y+16}h10l6 6v18h-16zM{x+26} {y+16}v6h6", FRACO)
    s += t(x + 46, y + 25, nome, 13, TEXTO, 500) + t(x + 46, y + 42, nota, 12, FRACO)
    return s + (x_(x + 190, y + 14) if fechar else "")


def x_(x, y):
    return traco(f"M{x-4} {y-4}l8 8M{x+4} {y-4}l-8 8", TEXTO, 1.6)


def compositor(y, texto, x=32, w=664):
    s = r(x, y, w, 52, "#181818", 26, "#2A2A2A", nome="campo") + traco(f"M{x+22} {y+26}h14M{x+29} {y+19}v14", TEXTO, 2) + t(x + 56, y + 31, texto, 14, FRACO if texto.startswith("Message") else TEXTO)
    return s + f'<circle id="enviar-{y}" cx="{x+w-27}" cy="{y+26}" r="18" fill="#F2F2F2"/>' + traco(f"M{x+w-27} {y+33}v-13M{x+w-33} {y+25}l6 -6l6 6", "#111111", 2)


def conversa():
    s = r(8, 8, 712, 884, "#0E0E0E", 16, nome="painel") + mascote("coder", 326, 32, 76) + t(364, 130, "Coder", 15, TEXTO, 600, anc="middle")
    s += imagem(456, 176, 240, 150) + arquivo(488, 336, "spec.pdf", "PDF, 240 KB", False)
    s += r(414, 402, 282, 42, "#1C66EE", 20, nome="balao-voce") + t(430, 428, "The button is off in this screenshot", 14, "#FFFFFF")
    s += r(32, 464, 420, 42, "#242424", 20, nome="balao-agente") + t(48, 490, "The padding is wrong in Button.tsx. I can fix it.", 14)
    s += imagem(32, 712, 88, 72) + f'<circle id="tirar" cx="112" cy="720" r="10" fill="#000000"/>' + x_(112, 720) + arquivo(132, 728, "log.txt", "Text, 12 KB")
    return s + compositor(800, "What is wrong here?")


def estados():
    s = r(732, 8, 700, 884, "#0E0E0E", 16, nome="painel") + t(764, 52, "Model without images", 13, FRACO, 500)
    s += imagem(764, 76, 88, 72) + f'<circle id="ponto" cx="768" cy="172" r="4" fill="{ACAO}"/>' + t(782, 177, "qwen3:8b can't see images. Coder will only know that one was sent.", 13, TEXTO)
    s += compositor(196, "What is wrong here?", 764, 636) + t(764, 316, "Dragging files over the conversation", 13, FRACO, 500)
    s += r(764, 336, 636, 300, "#141414", 20, "#F2F2F2", nome="soltar", esp=2) + traco("M1082 520v-52M1062 488l20 -20l20 20", TEXTO, 3) + t(1082, 566, "Drop to attach", 16, TEXTO, 600, anc="middle")
    s += t(1082, 590, "Images, PDF and text, up to 10 MB each", 13, FRACO, anc="middle")
    return s + t(764, 688, "You can also paste an image, or use the + button.", 13, FRACO)


if __name__ == "__main__":
    tela("anexos.svg", ("Conversa", conversa()), ("Estados", estados()))
