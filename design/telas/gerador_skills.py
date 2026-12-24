"""Gera as skills (V2-15): a aba em Plugins, o editor e a escolha por agente. 1440x900.
Uso: python3 gerador_skills.py"""
from gerador_conversa_v2 import t, r, traco, mascote, tela, TEXTO, FRACO
from gerador_permissoes import botao


def linha(y, nome, nota, origem, ags):
    s = t(60, y + 30, nome, 14, TEXTO, 600) + t(60, y + 51, nota, 13, FRACO) + t(596, y + 41, origem, 12, FRACO, anc="end")
    for j, ag in enumerate(ags):
        s += mascote(ag, 612 + j * 32, y + 23, 26)
    return s + r(60, y + 74, 680, 1, "#262626", nome="divisa")


def lista():
    s = r(8, 8, 784, 884, "#0E0E0E", 16, nome="painel") + t(40, 66, "Plugins", 26, TEXTO, 600)
    s += t(40, 116, "Apps", 14, FRACO, 500) + t(92, 116, "Skills", 14, TEXTO, 600) + r(92, 126, 38, 2, "#F2F2F2", 1, nome="aba-ativa") + r(40, 128, 720, 1, "#262626", nome="divisa")
    s += t(40, 164, "Step-by-step guides that your agents read when a task calls for them.", 14, FRACO) + botao(640, 142, 120, "New skill", True)
    todos = ("arquiteto", "coder", "revisor", "devops")
    s += t(40, 222, "Yours", 15, TEXTO, 600) + r(40, 238, 720, 150, "#181818", 18, "#2A2A2A", nome="cartao")
    s += linha(238, "release-notes", "Writes the notes of a version from the commits", "", todos) + linha(313, "weekly-report", "Sums up the week for the team", "", ("arquiteto",))
    s += t(40, 436, "From this project", 15, TEXTO, 600) + r(40, 452, 720, 75, "#181818", 18, "#2A2A2A", nome="cartao")
    s += linha(452, "deploy", "Publishes the site and checks it", ".claude/skills", ("devops",))
    return s + t(40, 556, "Project skills are read from .claude/skills and .agents/skills. Edit them in the project.", 13, FRACO)


def editor():
    x, w = 804, 628
    s = r(x, 8, w, 520, "#0E0E0E", 16, nome="painel") + t(x + 32, 60, "Edit skill", 18, TEXTO, 600)
    for y, rotulo, valor in ((92, "Name", "release-notes"), (174, "When to use it", "Writes the notes of a version from the commits")):
        s += t(x + 32, y + 8, rotulo, 14, TEXTO, 500) + r(x + 32, y + 20, w - 64, 40, "#181818", 12, "#333333", nome="campo") + t(x + 48, y + 45, valor, 14)
    s += t(x + 32, 264, "Steps", 14, TEXTO, 500) + r(x + 32, 276, w - 64, 168, "#181818", 12, "#333333", nome="campo")
    for k, txt in enumerate(("1. List the commits since the last tag.", "2. Group them by feature, fix and other.", "3. Write one line for each, for people who use the app.")):
        s += t(x + 48, 304 + k * 24, txt, 14)
    return s + t(x + 32, 487, "Delete", 14, "#FF7B7B", 600) + botao(x + w - 254, 462, 100, "Cancel") + botao(x + w - 142, 462, 110, "Save", True)


def por_agente():
    x, w = 804, 628
    s = r(x, 540, w, 352, "#0E0E0E", 16, nome="painel") + mascote("devops", x + 32, 568, 40) + t(x + 86, 594, "Edit DevOps", 18, TEXTO, 600) + t(x + 32, 650, "Skills it can use", 14, TEXTO, 500)
    for k, (nome, ligada) in enumerate((("release-notes", True), ("deploy", True), ("weekly-report", False))):
        px = x + 32 + k * 180
        s += r(px, 666, 168, 44, "#181818", 14, "#F2F2F2" if ligada else "#333333", nome="skill") + t(px + 16, 693, nome, 14, TEXTO if ligada else FRACO, 500)
        if ligada:
            s += traco(f"M{px+138} {688}l5 5 9 -10", TEXTO, 2)
    return s + t(x + 32, 742, "New skills start on for every agent.", 13, FRACO)


if __name__ == "__main__":
    tela("skills.svg", ("Lista", lista()), ("Editor", editor()), ("Por agente", por_agente()))
