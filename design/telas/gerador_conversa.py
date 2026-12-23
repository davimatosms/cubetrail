"""Gera a tela principal (conversa com os agentes), 1440x900. Uso: python3 gerador_conversa.py"""
import os, re
from html import escape
AQUI = os.path.dirname(os.path.abspath(__file__))
FUNDO, LATERAL, CARTAO, LINHA = "#000000", "#0C0C0C", "#161616", "#2A2A2A"
TEXTO, FRACO, GELO, AZUL, ACAO, VERDE = "#F2F2F2", "#A1A1A1", "#FFFFFF", "#F2F2F2", "#FF9A4A", "#5FE0B0"
OLHO = "M0 -88C30 -88 48 -46 48 0C48 48 30 88 0 88C-26 88 -46 64 -46 42C-46 24 -12 20 -12 4C-12 -10 -48 -14 -48 -34C-48 -64 -28 -88 0 -88Z"
AGENTES = {"arquiteto": ("#8B7BFF", "#4A3BE0"), "coder": ("#4DB5FF", "#1C66EE"), "revisor": ("#4FE0C0", "#0E9C94"), "devops": ("#FF9CC2", "#D8488C")}
n = 0


def nid(p):
    global n
    n += 1
    return f"{p}-{n}"


def t(x, y, s, tam=14, cor=TEXTO, peso=400, fonte="Inter", anc="start"):
    return f'<text id="{nid("txt")}" x="{x}" y="{y}" font-family="{fonte}" font-size="{tam}" font-weight="{peso}" fill="{cor}" text-anchor="{anc}" xml:space="preserve">{escape(s)}</text>'


def r(x, y, w, h, cor, raio=0, borda=None, a=1, nome="caixa", esp=1):
    b = f' stroke="{borda}" stroke-width="{esp}"' if borda else ""
    return f'<rect id="{nid(nome)}" x="{x}" y="{y}" width="{w}" height="{h}" rx="{raio}" fill="{cor}" fill-opacity="{a}"{b}/>'


def avatar(ag, x, y, l=32):
    e = l / 1024
    return (f'<g id="{nid("avatar-"+ag)}"><rect id="{nid("cubo")}" x="{x}" y="{y}" width="{l}" height="{l}" rx="{l*.32}" fill="url(#g{ag})"/>'
            f'<rect id="{nid("borda")}" x="{x+1}" y="{y+1}" width="{l-2}" height="{l-2}" rx="{l*.3}" fill="none" stroke="#FFFFFF" stroke-opacity="0.55" stroke-width="{l*.05}"/>'
            + "".join(f'<path id="{nid("olho")}" d="{OLHO}" transform="translate({x+l*q} {y+l*.5}) scale({e*1.75})" fill="#FFFFFF"/>' for q in (.35, .67)) + "</g>")


def traco(d, cor=FRACO, esp=1.8):
    return f'<path id="{nid("icone")}" d="{d}" fill="none" stroke="{cor}" stroke-width="{esp}" stroke-linecap="round" stroke-linejoin="round"/>'


def seta(x, y):
    return traco(f"M{x} {y}l5 5l5 -5")


def check(x, y, cor=VERDE):
    return traco(f"M{x} {y}l4 4l8 -8", cor, 2)


def lateral():
    s = r(0, 0, 264, 900, LATERAL, nome="lateral") + r(263, 0, 1, 900, LINHA, nome="divisa")
    logo = open(os.path.join(AQUI, "..", "marca", "cubetrail-logo-escuro.svg")).read()
    corpo = re.sub(r'<rect id="fundo" width="1760"[^>]*/>', "", logo[logo.index("</defs>") + 7:logo.rindex("</svg>")], count=1)
    s += f'<g id="logo" transform="translate(9 8) scale(0.125)">{corpo}</g>'
    s += r(16, 80, 232, 40, AZUL, 10, nome="botao-nova") + traco("M84 95V105M79 100H89", "#111111", 2) + t(98, 105, "Nova thread", 14, "#111111", 600)
    s += t(20, 156, "Threads", 12, FRACO, 600)
    for k, (nome, info, sel) in enumerate((("Limite de passos do agente", "Aguardando você", 1), ("Streaming do Ollama", "Concluída", 0), ("Migrations do SQLite", "Concluída", 0), ("Cards de tool call", "Concluída", 0))):
        y = 168 + k * 56
        if sel:
            s += r(12, y, 240, 52, "#1F1F1F", 10, nome="thread-ativa") + f'<circle id="{nid("ponto")}" cx="236" cy="{y+26}" r="4" fill="{ACAO}"/>'
        s += t(24, y + 22, nome, 14, TEXTO, 600 if sel else 400) + t(24, y + 40, info, 12, ACAO if sel else FRACO)
    s += t(20, 428, "Agentes", 12, FRACO, 600)
    for k, (ag, mod, st, cor) in enumerate((("arquiteto", "grok-3", "Livre", FRACO), ("coder", "qwen2.5-coder:7b", "Pausado", ACAO), ("revisor", "grok-3", "Livre", FRACO), ("devops", "qwen2.5-coder:7b", "Livre", FRACO))):
        y = 442 + k * 52
        s += avatar(ag, 20, y + 6) + t(64, y + 20, "@" + ag, 14, TEXTO, 500) + t(64, y + 37, mod, 12, FRACO) + t(244, y + 20, st, 12, cor, anc="end")
    return s


def conversa():
    s = r(264, 63, 856, 1, LINHA, nome="divisa") + t(304, 38, "Limite de passos do agente", 16, TEXTO, 600)
    s += r(970, 16, 110, 32, CARTAO, 8, LINHA, nome="botao-parar") + r(986, 27, 10, 10, TEXTO, 2, nome="parar") + t(1004, 37, "Parar tudo", 13, TEXTO, 500)
    # usuário
    s += r(616, 84, 464, 68, "#2B2B2B", 16, nome="balao-usuario") + t(636, 112, "@arquiteto", 14, GELO, 600) + t(716, 112, "precisamos impedir que um agente fique", 14) + t(636, 134, "em loop chamando ferramentas sem parar.", 14)
    # arquiteto
    s += avatar("arquiteto", 304, 176) + t(352, 190, "@arquiteto", 14, TEXTO, 600) + t(1080, 190, "1.240 tokens, 980 em cache", 12, FRACO, anc="end")
    s += t(352, 214, "O limite fica no guard.go, antes de cada chamada ao LLM. Ao chegar em 8 passos,", 14) + t(352, 236, "o turno para e você recebe um aviso.", 14)
    s += t(352, 258, "@coder", 14, GELO, 600) + t(411, 258, "implemente e inclua um teste.", 14)
    # coder
    s += avatar("coder", 304, 286) + t(352, 300, "@coder", 14, TEXTO, 600) + t(1080, 300, "2.110 tokens, 1.640 em cache", 12, FRACO, anc="end")
    s += t(352, 324, "Li o loop principal e preparei a mudança.", 14)
    s += r(352, 340, 728, 44, CARTAO, 10, LINHA, nome="cartao-ferramenta") + check(368, 362) + t(392, 367, "fs_read", 13, TEXTO, 400, "Menlo") + t(460, 367, "internal/orchestrator/runner.go", 13, FRACO, 400, "Menlo") + seta(1052, 360)
    # aprovação
    s += r(352, 396, 728, 340, CARTAO, 14, ACAO, nome="cartao-aprovacao", esp=1.5)
    s += t(372, 426, "O @coder quer alterar um arquivo", 15, TEXTO, 600) + t(1060, 426, "Aguardando você", 13, ACAO, 600, anc="end")
    s += t(372, 450, "fs_write", 13, TEXTO, 400, "Menlo") + t(448, 450, "internal/orchestrator/guard.go", 13, FRACO, 400, "Menlo")
    s += r(372, 466, 688, 198, "#0A0A0A", 10, nome="diff")
    linhas = ((11, " ", "type Guard struct {"), (12, "-", "    steps int"), (12, "+", "    steps    int"), (13, "+", "    maxSteps int"), (14, " ", "}"), (15, " ", ""), (16, "+", "func (g *Guard) Allow() bool { return g.steps < g.maxSteps }"))
    for k, (num, op, cod) in enumerate(linhas):
        y = 474 + k * 26
        if op != " ":
            s += r(372, y, 688, 26, VERDE if op == "+" else "#FF6B81", a=.13, nome="linha")
        c = {"+": VERDE, "-": "#FF8FA0", " ": FRACO}[op]
        s += t(404, y + 18, str(num), 12, FRACO, 400, "Menlo", "end") + (t(418, y + 18, op, 13, c, 400, "Menlo") if op != " " else "")
        if cod:
            s += t(436, y + 18, cod, 13, TEXTO if op != " " else FRACO, 400, "Menlo")
    s += r(836, 680, 100, 40, CARTAO, 10, "#4A4A4A", nome="botao-recusar") + t(886, 705, "Recusar", 14, TEXTO, 600, anc="middle")
    s += r(948, 680, 112, 40, ACAO, 10, nome="botao-aprovar") + t(1004, 705, "Aprovar", 14, "#2A1200", 700, anc="middle")
    # campo de mensagem
    s += r(304, 768, 776, 100, CARTAO, 16, LINHA, nome="campo") + t(324, 800, "Escreva para a thread ou chame um agente com @", 14, FRACO)
    s += t(330, 846, "@", 18, FRACO, 500) + t(356, 845, "Chamar agente", 13, FRACO)
    s += r(1028, 820, 36, 36, AZUL, 10, nome="botao-enviar") + traco("M1046 846V830M1039 837L1046 830L1053 837", "#111111", 2.2)
    return s


def painel():
    s = r(1120, 0, 320, 900, LATERAL, nome="painel") + r(1120, 0, 1, 900, LINHA, nome="divisa")
    s += t(1144, 38, "Turno atual", 16, TEXTO, 600)
    s += t(1144, 84, "Passos do @coder", 13, FRACO) + t(1416, 84, "3 de 8", 13, TEXTO, 600, anc="end")
    for k in range(8):
        s += r(1144 + k * 34.5, 96, 30.5, 8, GELO if k < 3 else "#333333", 4, nome="passo")
    s += t(1144, 144, "Tokens da thread", 13, FRACO) + t(1416, 144, "3.350", 13, TEXTO, 600, anc="end")
    s += r(1144, 156, 272, 8, "#333333", 4, nome="tokens") + r(1144, 156, 213, 8, GELO, 4, nome="tokens-cache")
    s += t(1144, 186, "2.620 vieram do cache (78%)", 12, FRACO)
    s += r(1144, 212, 272, 1, LINHA, nome="divisa") + t(1144, 246, "Área de trabalho", 16, TEXTO, 600)
    s += t(1144, 276, "Worktree isolada", 13, FRACO) + t(1144, 298, "data/worktrees/limite-passos", 12, TEXTO, 400, "Menlo")
    s += t(1144, 332, "Arquivos alterados", 13, FRACO) + t(1144, 354, "Nenhum ainda", 13)
    s += r(1144, 382, 272, 1, LINHA, nome="divisa") + t(1144, 416, "Caminho da tarefa", 16, TEXTO, 600)
    s += r(1159, 452, 2, 116, LINHA, nome="trilha")
    for k, (ag, txt, c) in enumerate((("arquiteto", "Definiu a solução", FRACO), ("coder", "Espera sua aprovação", ACAO), ("revisor", "Se for chamado", FRACO))):
        y = 436 + k * 58
        s += avatar(ag, 1144, y) + t(1188, y + 14, "@" + ag, 14, TEXTO, 500) + t(1188, y + 31, txt, 12, c)
    return s


if __name__ == "__main__":
    logo = open(os.path.join(AQUI, "..", "marca", "cubetrail-logo-escuro.svg")).read()
    defs = re.search(r"<defs>(.*?)</defs>", logo, re.S).group(1)
    defs += "".join(f'<linearGradient id="g{a}" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="{c}"/><stop offset="1" stop-color="{d}"/></linearGradient>' for a, (c, d) in AGENTES.items())
    corpo = "".join(f'<g id="{nm}">{fn()}</g>' for nm, fn in (("Lateral", lateral), ("Conversa", conversa), ("Painel", painel)))
    open(os.path.join(AQUI, "conversa.svg"), "w").write(f'<svg xmlns="http://www.w3.org/2000/svg" width="1440" height="900" viewBox="0 0 1440 900"><defs>{defs}</defs>{r(0, 0, 1440, 900, FUNDO, nome="tela")}{corpo}</svg>')
