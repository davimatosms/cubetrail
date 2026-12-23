"""Gera a conversa no estilo Dots: agentes na lateral, mascote no topo, trabalho ao lado. 1440x900.
Uso: python3 gerador_conversa_v2.py"""
import os, re, sys
AQUI = os.path.dirname(os.path.abspath(__file__))
sys.path[:0] = [AQUI, os.path.join(AQUI, "..")]
from gerador_conversa import t, r, traco, check, nid, AGENTES, OLHO, TEXTO, FRACO, ACAO, VERDE
from gerador_congelado import CAPUZ, BICO
from gerador_fofo import ROSTO
NOMES = {"arquiteto": "Arquiteto", "coder": "Coder", "revisor": "Revisor", "devops": "DevOps"}
ESCURO = {"arquiteto": "#2A1F8F", "coder": "#0C2F86", "revisor": "#075550", "devops": "#7E1F4E"}
P = "#17171B"
ACESSORIO = {
    "arquiteto": f'<path d="M250 262C214 150 380 70 540 84C720 98 826 176 780 250C700 226 420 226 250 262Z" fill="{P}"/><path d="M520 92L540 34" stroke="{P}" stroke-width="34" stroke-linecap="round"/>',
    "coder": f'<path d="M168 520C150 60 874 60 856 520" fill="none" stroke="{P}" stroke-width="60" stroke-linecap="round"/><rect x="106" y="440" width="120" height="230" rx="56" fill="{P}"/><rect x="798" y="440" width="120" height="230" rx="56" fill="{P}"/>',
    "revisor": f'<circle cx="396" cy="500" r="122" fill="none" stroke="{P}" stroke-width="34"/><circle cx="640" cy="500" r="122" fill="none" stroke="{P}" stroke-width="34"/>',
    "devops": '<path d="M214 330C214 40 810 40 810 330Z" fill="#FFC64A"/><rect x="462" y="80" width="100" height="250" rx="40" fill="#FFE09A"/><rect x="150" y="306" width="724" height="62" rx="31" fill="#F2A41F"/>',
}


def mascote(ag, x, y, l):
    s = f'<g id="{nid("mascote-"+ag)}" transform="translate({x} {y}) scale({l/1024})">'
    s += f'<rect id="{nid("gelo")}" x="0" y="0" width="1024" height="1024" rx="320" fill="url(#g{ag})"/><rect id="{nid("borda")}" x="26" y="26" width="972" height="972" rx="296" fill="none" stroke="#FFFFFF" stroke-opacity="0.55" stroke-width="44"/>'
    s += f'<path id="{nid("capuz")}" d="{CAPUZ}" fill="{ESCURO[ag]}"/><path id="{nid("rosto")}" d="{ROSTO}" transform="translate(133 42) scale(0.74)" fill="#FFFFFF"/>'
    for ox in (406, 630):
        s += f'<path id="{nid("olho")}" d="{OLHO}" transform="translate({ox} 500)" fill="{P}"/>'
    return s + f'<path id="{nid("bico")}" d="{BICO}" transform="translate(518 650)" fill="{ACAO}"/>{ACESSORIO[ag]}</g>'


def icone(nome, x, y, l=20, cor=FRACO):
    """Ícone de telas/icones: ui-* (Lucide, traço) ou app-* (Simple Icons, preenchido)."""
    svg = open(os.path.join(AQUI, "icones", nome + ".svg")).read()
    miolo = re.search(r"<svg[^>]*>(.*)</svg>", svg, re.S).group(1)
    miolo = re.sub(r"<title>.*?</title>", "", miolo)
    estilo = f'fill="none" stroke="{cor}" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"' if nome.startswith("ui-") else f'fill="{cor}"'
    return f'<g id="{nid(nome)}" transform="translate({x} {y}) scale({l/24})" {estilo}>{miolo}</g>'


def lateral(ativo):
    s = "".join(f'<circle id="{nid("janela")}" cx="{24+k*20}" cy="26" r="6" fill="{c}"/>' for k, c in enumerate(("#FF5F57", "#FEBC2E", "#28C840")))
    s += t(20, 76, "Agentes", 13, FRACO, 500) + traco("M225 66V76M220 71H230", FRACO)
    for k, (ag, msg, hora) in enumerate((("arquiteto", "Passei a tarefa ao Coder", "14:30"), ("coder", "Posso alterar o guard.go?", "14:34"), ("revisor", "Nada para corrigir", "09:00"), ("devops", "Todos os testes passaram", "Ontem"))):
        y, sel = 90 + k * 64, ag == ativo
        if sel:
            s += r(8, y, 232, 60, "#1F1F1F", 14, nome="agente-ativo")
        s += mascote(ag, 18, y + 11, 38) + t(68, y + 27, NOMES[ag], 14, TEXTO, 600) + t(230, y + 27, hora, 12, FRACO, anc="end")
        s += t(68, y + 45, msg, 12, TEXTO if sel else FRACO)
        if ag == "coder":
            s += f'<circle id="{nid("aviso")}" cx="54" cy="{y+14}" r="6" fill="{ACAO}" stroke="{"#1F1F1F" if sel else "#000000"}" stroke-width="2"/>'
    for k, (nome, ic) in enumerate((("Agendadas", "ui-clock"), ("Plugins", "ui-puzzle"), ("Atividade", "ui-activity"), ("Configurações", "ui-settings-2"))):
        y, c = 722 + k * 42, TEXTO if nome == ativo else FRACO
        if nome == ativo:
            s += r(8, y, 232, 40, "#1F1F1F", 12, nome="item-ativo")
        s += icone(ic, 20, y + 10, 20, c) + t(54, y + 25, nome, 14, c, 500 if nome == ativo else 400)
    return s


def balao(y, linhas, larg, meu=False):
    h = 20 + 22 * len(linhas)
    x = 828 - larg if meu else 268
    s = r(x, y, larg, h, "#1C66EE" if meu else "#242424", 20, nome="balao-voce" if meu else "balao-agente")
    return s + "".join(t(x + 16, y + 26 + k * 22, l, 14, "#FFFFFF" if meu else TEXTO) for k, l in enumerate(linhas))


def conversa():
    s = r(252, 8, 592, 884, "#0E0E0E", 16, nome="painel-conversa")
    s += mascote("coder", 510, 24, 76) + t(548, 122, "Coder", 15, TEXTO, 600, anc="middle") + t(548, 142, "Esperando sua resposta", 13, ACAO, 500, anc="middle")
    s += t(548, 182, "Hoje, 14:28", 12, FRACO, anc="middle")
    s += balao(196, ["O streaming do Ollama já está pronto?"], 284, True)
    s += balao(250, ["Está. Os testes passaram e já deixei salvo."], 312)
    s += t(548, 322, "Arquiteto passou uma tarefa para o Coder", 12, FRACO, anc="middle")
    s += balao(340, ["Um agente não pode ficar em loop chamando", "ferramentas. Limita em 8 passos."], 336, True)
    s += balao(416, ["Certo. Vou ler o loop principal primeiro."], 296)
    s += check(284, 481) + t(306, 486, "Leu o runner.go", 13, FRACO)
    s += balao(504, ["O lugar certo é o guard.go, que roda antes de cada", "chamada ao modelo. A mudança está aberta ao lado."], 384)
    s += r(268, 580, 372, 128, "#181818", 20, "#3A3A3A", nome="cartao-aprovacao") + f'<circle id="{nid("ponto")}" cx="290" cy="605" r="4" fill="{ACAO}"/>'
    s += t(304, 610, "Posso alterar o guard.go?", 15, TEXTO, 600) + t(304, 632, "9 linhas novas, 1 removida", 13, FRACO)
    s += r(284, 652, 164, 40, TEXTO, 20, nome="botao-aprovar") + t(366, 677, "Aprovar", 14, "#111111", 600, anc="middle")
    s += r(460, 652, 164, 40, "#2B2B2B", 20, nome="botao-recusar") + t(542, 677, "Recusar", 14, TEXTO, 600, anc="middle")
    s += r(268, 824, 560, 52, "#1C1C1C", 26, "#333333", nome="campo") + traco("M294 843V857M287 850H301", TEXTO) + t(320, 855, "Mensagem para o Coder", 14, FRACO)
    return s + f'<circle id="{nid("enviar")}" cx="802" cy="850" r="17" fill="{TEXTO}"/>' + traco("M802 857V843M796 849L802 843L808 849", "#111111", 2.2)


def trabalho():
    s = r(856, 8, 576, 884, "#0E0E0E", 16, nome="painel-trabalho")
    s += r(868, 20, 140, 34, "#242424", 10, nome="aba") + t(884, 42, "guard.go", 13, TEXTO, 500) + traco("M986 33L994 41M994 33L986 41", FRACO, 1.6)
    s += traco("M1402 31L1412 41M1412 31L1402 41", FRACO)
    s += t(880, 86, "internal/orchestrator/guard.go", 13, FRACO, 400, "Menlo") + t(1376, 86, "+9", 13, VERDE, 600, anc="end") + t(1408, 86, "-1", 13, "#FF8FA0", 600, anc="end")
    s += r(856, 104, 576, 1, "#2A2A2A", nome="divisa")
    cod = ((1, " ", "package orchestrator"), (2, " ", ""), (3, " ", "// Guard impede que um agente fique em loop."), (4, " ", "type Guard struct {"), (5, "-", "    steps int"), (5, "+", "    steps    int"), (6, "+", "    maxSteps int"), (7, " ", "}"), (8, " ", ""),
           (9, "+", "func (g *Guard) Allow() bool {"), (10, "+", "    if g.steps >= g.maxSteps {"), (11, "+", "        return false"), (12, "+", "    }"), (13, "+", "    g.steps++"), (14, "+", "    return true"), (15, "+", "}"))
    assert sum(o == "+" for _, o, _ in cod) == 9 and sum(o == "-" for _, o, _ in cod) == 1
    for k, (num, op, l) in enumerate(cod):
        y, c = 118 + k * 28, {"+": VERDE, "-": "#FF8FA0", " ": FRACO}[op]
        if op != " ":
            s += r(856, y, 576, 28, c, a=.12, nome="linha")
        s += t(900, y + 19, str(num), 12, FRACO, 400, "Menlo", "end") + (t(914, y + 19, op, 13, c, 400, "Menlo") if op != " " else "")
        if l:
            s += t(936, y + 19, l, 13, TEXTO if op != " " else FRACO, 400, "Menlo")
    return s


def tela(arquivo, *camadas, defs_extra=""):
    defs = defs_extra + "".join(f'<linearGradient id="g{a}" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="{c}"/><stop offset="1" stop-color="{d}"/></linearGradient>' for a, (c, d) in AGENTES.items())
    corpo = "".join(f'<g id="{nm}">{svg}</g>' for nm, svg in camadas)
    open(os.path.join(AQUI, arquivo), "w").write(f'<svg xmlns="http://www.w3.org/2000/svg" width="1440" height="900" viewBox="0 0 1440 900"><defs>{defs}</defs>{r(0, 0, 1440, 900, "#000000", nome="tela")}{corpo}</svg>')


if __name__ == "__main__":
    tela("conversa-v2.svg", ("Lateral", lateral("coder")), ("Conversa", conversa()), ("Trabalho", trabalho()))
