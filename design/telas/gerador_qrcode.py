"""Gera o pareamento por QR code (V2-37): o código no computador, a chegada no celular e o que aparece sem conexão. 1440x900.
Uso: python3 gerador_qrcode.py matriz.txt   (linhas de 0 e 1 do código de exemplo)"""
import sys
from gerador_conversa_v2 import t, r, traco, mascote, tela, TEXTO, FRACO, ACAO

VERDE = "#5BE3B0"
MATRIZ = open(sys.argv[1]).read().split()


def codigo(x, y, lado):
    m = lado / (len(MATRIZ) + 8)
    d = "".join(f"M{x+(c+4)*m:.2f} {y+(l+4)*m:.2f}h{m:.2f}v{m:.2f}h-{m:.2f}z" for l, linha in enumerate(MATRIZ) for c, v in enumerate(linha) if v == "1")
    return r(x, y, lado, lado, "#FFFFFF", 16, nome="fundo-do-codigo") + f'<path id="codigo" d="{d}" fill="#000000"/>'


def computador():
    s = t(80, 70, "On the computer", 18, TEXTO, 600) + t(80, 94, "Settings, Phone. The code works once, for 5 minutes.", 13, FRACO)
    s += r(80, 120, 620, 560, "#181818", 18, "#2C2C2C", nome="cartao")
    s += t(108, 162, "Use CubeTrail on your phone", 16, TEXTO, 600) + t(108, 186, "Point the camera of your phone at the code. Nothing to install.", 13, FRACO)
    s += codigo(108, 212, 260)
    for k, linha in enumerate(("Works from anywhere while this", "computer is on and CubeTrail is open.", "", "Your messages travel encrypted.", "The server between them cannot", "read them.")):
        s += t(396, 240 + k * 22, linha, 13, FRACO)
    s += r(396, 396, 132, 40, "#2B2B2B", 20, nome="botao") + t(462, 421, "New code", 14, TEXTO, 600, anc="middle")
    s += traco("M108 506H672", "#2C2C2C") + t(108, 544, "My phone", 14, TEXTO, 600) + f'<circle cx="113" cy="562" r="4" fill="{VERDE}"/>' + t(124, 567, "Connected", 13, FRACO)
    return s + r(574, 534, 98, 40, "#2B2B2B", 20, nome="remover") + t(623, 559, "Remove", 14, TEXTO, 600, anc="middle")


def celular(x, titulo, nota, miolo):
    return t(x, 70, titulo, 18, TEXTO, 600) + t(x, 94, nota, 13, FRACO) + r(x, 120, 280, 560, "#000000", 34, "#3A3A3A", nome="celular") + miolo


def chegada():
    x = 780
    m = mascote("coder", x + 96, 250, 88) + t(x + 140, 384, "Pair this phone?", 20, TEXTO, 600, anc="middle")
    m += t(x + 140, 412, "It can chat and answer requests.", 13, FRACO, anc="middle") + t(x + 140, 432, "It cannot change settings.", 13, FRACO, anc="middle")
    m += r(x + 24, 470, 232, 46, "#181818", 12, "#2C2C2C", nome="nome") + t(x + 40, 498, "My phone", 14, TEXTO)
    return celular(x, "On the phone", "The camera opens this page.", m + r(x + 24, 532, 232, 46, "#F2F2F2", 23, nome="parear") + t(x + 140, 560, "Pair", 15, "#000000", 600, anc="middle"))


def desligado():
    x = 1100
    m = mascote("coder", x + 96, 270, 88) + f'<circle cx="{x+58}" cy="{403}" r="4" fill="{ACAO}"/>' + t(x + 148, 408, "Computer is offline", 16, TEXTO, 600, anc="middle")
    m += t(x + 140, 436, "Turn it on and open CubeTrail.", 13, FRACO, anc="middle") + t(x + 140, 456, "This page connects by itself.", 13, FRACO, anc="middle")
    return celular(x, "When the computer is off", "The phone waits and tries again.", m)


if __name__ == "__main__":
    tela("qrcode.svg", ("Computador", computador()), ("Chegada", chegada()), ("Desligado", desligado()))
