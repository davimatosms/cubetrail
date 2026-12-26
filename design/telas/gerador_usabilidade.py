"""Gera as telas de retorno ao usuário: uso do plano, resposta a caminho, tarefa entre agentes e
primeiro agente. 1440x900 cada. Uso: python3 gerador_usabilidade.py"""
import gerador_conversa_v2 as base
from gerador_conversa_v2 import t, r, traco, icone, mascote, tela, nid, AGENTES, TEXTO, FRACO
from gerador_plugins import botao
from gerador_primeiro_uso import grande

AZUL, ROXO = "#6F9BFF", "#4A3BE0"
NOMES = {"arquiteto": "Architect", "coder": "Coder", "revisor": "Reviewer", "devops": "DevOps", "pessoal": "Personal agent"}
AGENTES["pessoal"] = ("#C3D0F2", "#6C7EB4")
base.ESCURO["pessoal"] = "#2C3A66"
base.ACESSORIO["pessoal"] = f'<path d="M512 838L372 762V914Z M512 838L652 762V914Z" fill="{ROXO}"/><circle cx="512" cy="838" r="42" fill="#8B7BFF"/>'


def janela():
    return "".join(f'<circle id="{nid("janela")}" cx="{24+k*20}" cy="26" r="6" fill="{c}"/>' for k, c in enumerate(("#FF5F57", "#FEBC2E", "#28C840")))


def lateral(ativo, linhas, item=""):
    s = janela() + t(20, 76, "Agents", 13, FRACO, 500) + traco("M225 66V76M220 71H230", FRACO)
    for k, (ag, msg, hora, novo) in enumerate(linhas):
        y, sel = 90 + k * 64, ag == ativo
        s += r(8, y, 232, 60, "#1F1F1F", 14, nome="agente-ativo") if sel else ""
        s += mascote(ag, 18, y + 11, 38) + t(68, y + 27, NOMES[ag], 14, TEXTO, 600) + t(68, y + 45, msg, 12, TEXTO if novo else FRACO)
        s += f'<circle id="{nid("novo")}" cx="225" cy="{y+22}" r="5" fill="{AZUL}"/>' if novo else t(230, y + 27, hora, 12, FRACO, anc="end")
    for k, (nome, ic) in enumerate((("Scheduled", "ui-clock"), ("Library", "ui-folder"), ("Plugins", "ui-puzzle"), ("Activity", "ui-activity"), ("Settings", "ui-settings-2"))):
        y = 690 + k * 42
        s += r(8, y - 4, 232, 40, "#1F1F1F", 12, nome="item-ativo") if nome == item else ""
        s += icone(ic, 20, y + 6, 20, TEXTO if nome == item else FRACO) + t(54, y + 21, nome, 14, TEXTO if nome == item else FRACO)
    return s


def painel(ag, estado):
    s = r(252, 8, 1180, 884, "#0E0E0E", 16, nome="painel-conversa")
    s += mascote(ag, 804, 28, 76) + t(842, 128, NOMES[ag], 15, TEXTO, 600, anc="middle") + t(842, 148, estado, 13, FRACO, anc="middle")
    s += r(268, 824, 1148, 52, "#1C1C1C", 26, "#333333", nome="campo") + traco("M294 843V857M287 850H301", TEXTO) + t(320, 855, f"Message {NOMES[ag]}", 14, FRACO)
    return s + f'<circle id="{nid("enviar")}" cx="1390" cy="850" r="17" fill="{TEXTO}"/>' + traco("M1390 857V843M1384 849L1390 843L1396 849", "#111111", 2.2)


def balao(y, linhas, larg, meu=False):
    x = 1416 - larg if meu else 268
    s = r(x, y, larg, 20 + 22 * len(linhas), ROXO if meu else "#242424", 20, nome="balao-voce" if meu else "balao-agente")
    return s + "".join(t(x + 16, y + 26 + k * 22, l, 14, "#FFFFFF" if meu else TEXTO) for k, l in enumerate(linhas))


def pontinhos(x, y):
    """Balão com os três pontos em alturas diferentes, como um quadro da animação."""
    s = r(x, y, 74, 42, "#242424", 20, nome="balao-pensando")
    return s + "".join(f'<circle id="{nid("ponto")}" cx="{x+21+k*16}" cy="{y+21-dy}" r="4" fill="{TEXTO}" fill-opacity="{op}"/>' for k, (dy, op) in enumerate(((0, .45), (5, 1), (1, .7))))


def ligacao(y, antes, link):
    """Aviso no meio da conversa, com o atalho para a conversa do outro agente."""
    return t(842, y, f"{antes} ·", 13, FRACO, anc="end") + t(850, y, link, 13, AZUL, 500)


PARADOS = (("coder", "Writes and changes the code", "", False), ("revisor", "Looks for mistakes", "", False))


def limite(y, nome, uso, zera):
    s = t(276, y, nome, 14, TEXTO, 600) + t(556, y, f"{uso}% used", 14, TEXTO, 500, anc="end")
    s += r(276, y + 12, 280, 8, "#333333", 4, nome="trilho") + r(276, y + 12, 280 * uso / 100, 8, AZUL, 4, nome="usado")
    return s + t(276, y + 40, zera, 13, FRACO)


def uso():
    s = painel("arquiteto", "Plans the solution and splits the work")
    s += balao(190, ["Plan the login screen, please"], 226, True) + balao(246, ["Done. I split it into three steps. Shall I hand the first one to Coder?"], 470)
    x, y = 260, 520
    s += r(x, y, 312, 290, "#1B1B1B", 20, "#3A3A3A", nome="cartao-uso")
    s += t(276, y + 32, "Plan usage", 15, TEXTO, 600) + t(556, y + 32, "Claude Pro", 13, FRACO, anc="end")
    s += limite(y + 68, "Last 5 hours", 14, "Resets in 3 h 12 min") + limite(y + 140, "This week", 34, "Resets Wednesday at 4:00 PM")
    s += r(276, y + 200, 280, 1, "#333333", nome="divisa") + t(276, y + 228, "ChatGPT", 14, TEXTO, 600) + t(556, y + 228, "See usage", 13, AZUL, 500, anc="end")
    return s + t(276, y + 250, "ChatGPT shows it on its own page.", 13, FRACO) + t(276, y + 274, "Updated 2 min ago", 12, FRACO)


def pensando():
    s = painel("arquiteto", "Thinking")
    s += balao(190, ["Hi"], 48, True) + balao(246, ["Hi! What are we going to build today?"], 278)
    return s + balao(302, ["I want DevOps to run the tests of the login screen"], 366, True) + pontinhos(268, 358)


def entregou():
    s = painel("arquiteto", "Plans the solution and splits the work")
    s += balao(190, ["I want DevOps to run the tests of the login screen"], 366, True) + balao(246, ["Sure. I asked DevOps to run them and tell you the result."], 404)
    return s + ligacao(322, "Architect handed a task to DevOps", "Open conversation")


def recebeu():
    s = painel("devops", "Working")
    s += ligacao(196, "New task from Architect", "See where it came from")
    s += mascote("arquiteto", 1380, 216, 36) + t(1366, 230, "Architect", 12, FRACO, 500, anc="end")
    s += r(966, 240, 400, 86, "#2A2550", 20, "#4A3BE0", nome="balao-do-colega")
    for k, l in enumerate(("Run all the tests of the login screen.", "If one fails, tell the user which one and why.", "Do not change any file.")):
        s += t(982, 263 + k * 22, l, 14, TEXTO)
    s += balao(342, ["On it. I will run the tests and tell you what I find."], 366)
    return s + traco("M286 413l4 4l8 -8", "#5FE0B0", 2) + t(308, 418, "Found 12 tests", 13, FRACO) + pontinhos(268, 436)


def passos(ativo, total=4):
    larg = [28 if k == ativo else 8 for k in range(total)]
    x, s = 720 - (sum(larg) + 8 * (total - 1)) / 2, ""
    for k, w in enumerate(larg):
        s += r(x, 852, w, 8, TEXTO if k == ativo else "#444444", 4, nome="passo")
        x += w + 8
    return s


def titulo(y, nome, sub):
    return janela() + t(720, y, nome, 32, TEXTO, 600, anc="middle") + t(720, y + 36, sub, 16, FRACO, anc="middle")


def modelos():
    s = titulo(110, "Create your first agent", "Start from a template or from scratch. You can create others later.")
    cartoes = (("pessoal", "Helps with your day:", "notes, plans, questions"), ("arquiteto", "Plans the solution", "and splits the work"), ("coder", "Writes and changes", "the code"),
               ("revisor", "Looks for mistakes", "before you approve"), ("devops", "Runs tests, builds", "and releases"), (None, "Choose the name, the look", "and what it does"))
    for k, (ag, l1, l2) in enumerate(cartoes):
        x, y, sel = 290 + k % 3 * 290, 192 + k // 3 * 270, k == 0
        s += r(x, y, 270, 250, "#161616", 24, TEXTO if sel else "#2A2A2A", nome=f"modelo-{ag or 'em-branco'}", esp=1.5 if sel else 1)
        if ag:
            s += mascote(ag, x + 87, y + 26, 96)
        else:
            s += r(x + 87, y + 26, 96, 96, "#1F1F1F", 30, "#444444", nome="em-branco") + traco(f"M{x+135} {y+58}V{y+90}M{x+119} {y+74}H{x+151}", TEXTO, 2.4)
        s += t(x + 135, y + 160, NOMES.get(ag, "From scratch"), 17, TEXTO, 600, anc="middle") + t(x + 135, y + 188, l1, 14, FRACO, anc="middle") + t(x + 135, y + 209, l2, 14, FRACO, anc="middle")
    return s + grande(440, 762, 160, "Back", False) + grande(612, 762, 388, "Continue") + passos(2)


def personalizar():
    s = titulo(110, "Make it yours", "Everything here can change later.") + mascote("pessoal", 660, 184, 120)
    for k, cor in enumerate(("pessoal", "arquiteto", "coder", "revisor", "devops")):
        x = 640 + k * 40
        s += f'<circle id="{nid("cor")}" cx="{x}" cy="336" r="12" fill="url(#g{cor})"/>' + (f'<circle id="{nid("cor-ativa")}" cx="{x}" cy="336" r="17" fill="none" stroke="{TEXTO}" stroke-width="2"/>' if k == 0 else "")
    for y, nome, valor in ((392, "Name", "Nico"), (478, "What it does", "Helps with your day: notes, plans, questions")):
        s += t(440, y, nome, 14, TEXTO, 600) + r(440, y + 12, 560, 46, "#161616", 14, "#2A2A2A", nome="campo") + t(456, y + 41, valor, 14, TEXTO)
    s += t(440, 564, "Instructions", 14, TEXTO, 600) + r(440, 576, 560, 118, "#161616", 14, "#2A2A2A", nome="campo")
    for k, l in enumerate(("You help the user organize the day.", "- Answer in a few sentences, in the user's language.", "- Ask when something important is missing.", "- Never change files without approval.")):
        s += t(456, 602 + k * 24, l, 14, TEXTO)
    return s + grande(440, 762, 160, "Back", False) + grande(612, 762, 388, "Create Nico") + passos(3)


if __name__ == "__main__":
    normal = (("arquiteto", "Done. I split it into three steps", "14:30", False), *PARADOS, ("devops", "Runs tests and releases", "", False))
    tela("uso-do-plano.svg", ("Lateral", lateral("arquiteto", normal, "Activity")), ("Conversa", uso()))
    tela("pensando.svg", ("Lateral", lateral("arquiteto", (("arquiteto", "Thinking…", "14:31", False), *normal[1:]))), ("Conversa", pensando()))
    entregue = ("arquiteto", "Sure. I asked DevOps to run…", "14:32", False)
    tela("tarefa-entregue.svg", ("Lateral", lateral("arquiteto", (entregue, *PARADOS, ("devops", "New task from Architect", "", True)))), ("Conversa", entregou()))
    tela("tarefa-recebida.svg", ("Lateral", lateral("devops", (entregue, *PARADOS, ("devops", "Working…", "14:32", False)))), ("Conversa", recebeu()))
    tela("primeiro-agente-1-modelo.svg", ("Modelos", modelos()))
    tela("primeiro-agente-2-ajustes.svg", ("Ajustes", personalizar()))
