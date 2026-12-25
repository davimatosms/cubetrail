"""Gera a organização da equipe (V2-34): fixar, duplicar, não lido, ocultar e "Needs you", em três momentos da lateral. 1440x900.
Uso: python3 gerador_equipe.py"""
from gerador_conversa_v2 import t, r, traco, mascote, icone, tela, nid, TEXTO, FRACO, ACAO

AZUL = "#4C8DFF"


def ponto(x, y, cor, raio=5):
    return f'<circle id="{nid("ponto")}" cx="{x}" cy="{y}" r="{raio}" fill="{cor}"/>'


def agente(ox, y, ag, nome, texto, hora="", ativo=False, fixo=False, novo=False, espera=False, menu=False):
    s = r(ox + 8, y, 264, 60, "#1F1F1F", 14, nome="agente-ativo") if ativo or menu else ""
    s += mascote(ag, ox + 18, y + 11, 38) + t(ox + 68, y + 27, nome, 14, TEXTO, 600)
    if fixo:
        s += icone("ui-pin", ox + 74 + len(nome) * 8, y + 15, 13, FRACO)
    s += t(ox + 68, y + 45, "Needs you" if espera else texto, 12, ACAO if espera else TEXTO if novo else FRACO, 600 if espera or novo else 400)
    if menu:
        s += "".join(ponto(ox + 238 + k * 7, y + 30, TEXTO, 1.8) for k in range(3))
    else:
        s += t(ox + 262, y + 27, hora, 12, FRACO, anc="end")
    return s + (ponto(ox + 257, y + 41, AZUL) if novo and not menu else "")


def momento(ox, titulo, nota):
    s = r(ox, 96, 280, 640, "#000000", 16, "#2A2A2A", nome="lateral") + t(ox, 52, titulo, 18, TEXTO, 600) + t(ox, 76, nota, 13, FRACO)
    return s + t(ox + 20, 130, "Agents", 13, FRACO, 500) + traco(f"M{ox+257} 120V130M{ox+252} 125H{ox+262}", FRACO)


def lista():
    s = momento(100, "The team at a glance", "Pinned first. Blue is new, orange waits for you.")
    s += agente(100, 146, "devops", "DevOps", "All tests passed", "14:40", fixo=True, novo=True)
    s += agente(100, 210, "arquiteto", "Architect", "The plan is ready", "14:30", ativo=True)
    return s + agente(100, 274, "coder", "Coder", "", "14:34", espera=True) + agente(100, 338, "revisor", "Reviewer", "Nothing to fix", "09:00")


def menu():
    ox = 560
    s = momento(ox, "The menu of an agent", "Opens from the three dots, on hover or focus.")
    s += agente(ox, 146, "devops", "DevOps", "All tests passed", "14:40", fixo=True) + agente(ox, 210, "arquiteto", "Architect", "The plan is ready", menu=True)
    s += agente(ox, 274, "coder", "Coder", "", "14:34", espera=True)
    s += r(ox + 64, 262, 208, 176, "#181818", 16, "#333333", nome="menu")
    for k, (ic, nome) in enumerate((("ui-pin", "Pin"), ("ui-copy", "Duplicate"), ("ui-mail", "Mark as unread"), ("ui-eye-off", "Hide"))):
        y = 268 + k * 41
        s += (r(ox + 70, y, 196, 40, "#2B2B2B", 10, nome="item-foco") if k == 0 else "") + icone(ic, ox + 82, y + 12, 16, TEXTO) + t(ox + 110, y + 25, nome, 14, TEXTO)
    return s


def ocultos():
    ox = 1020
    s = momento(ox, "Hidden agents", "They keep working. One that needs you comes back.")
    s += agente(ox, 146, "devops", "DevOps", "All tests passed", "14:40", fixo=True) + agente(ox, 210, "arquiteto", "Architect", "The plan is ready", "14:30", ativo=True)
    s += agente(ox, 274, "coder", "Coder", "", "14:34", espera=True)
    s += traco(f"M{ox+22} 362l5 5l5 -5", FRACO) + t(ox + 42, 369, "Hidden (1)", 13, FRACO, 500)
    return s + '<g opacity="0.6">' + agente(ox, 386, "revisor", "Reviewer", "Nothing to fix", "09:00") + "</g>"


if __name__ == "__main__":
    tela("equipe.svg", ("Lista", lista()), ("Menu", menu()), ("Ocultos", ocultos()))
