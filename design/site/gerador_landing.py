"""Gera o mockup da landing page: desktop (1440) e celular (390). Uso: python3 gerador_landing.py"""
import os, re, sys
AQUI = os.path.dirname(os.path.abspath(__file__))
sys.path[:0] = [AQUI, os.path.join(AQUI, ".."), os.path.join(AQUI, "..", "telas")]
from gerador_conversa_v2 import t, r, icone, mascote, nid, lateral, conversa, trabalho, NOMES, AGENTES, TEXTO, FRACO, ACAO, VERDE

PRETO, PAINEL, CARTAO, LINHA = "#000000", "#0E0E0E", "#161616", "#2A2A2A"
APPS = (("github", "#181717"), ("googlecalendar", "#4285F4"), ("slack", "#4A154B"), ("notion", "#111111"), ("trello", "#0052CC"), ("googledrive", "#1A73E8"), ("gmail", "#EA4335"), ("figma", "#F24E1E"), ("jira", "#0052CC"), ("linear", "#5E6AD2"))
PASSOS = (
    (None, "Você pede", ["Uma frase basta. Chame um agente pelo nome ou fale com o Arquiteto."]),
    ("arquiteto", "O Arquiteto divide", ["Ele lê o projeto, decide o caminho e passa cada parte a quem sabe fazer."]),
    ("coder", "O Coder escreve", ["A mudança aparece pronta ao lado da conversa, linha por linha."]),
    ("voce", "Você decide", ["De início, nada é gravado sem a sua resposta. Recusou? O agente tenta outro caminho."]),
    ("revisor", "O Revisor confere", ["Relê o que mudou e procura erros antes de você seguir em frente."]),
    ("devops", "O DevOps fecha", ["Roda os testes e prepara o commit, só com os arquivos aprovados."]),
)
IAS = (("ui-message-circle", "Seu plano", "Claude Code ou ChatGPT, com o login oficial de cada um.", "Nos limites do plano"),
       ("ui-download", "Seu computador", "Modelos abertos pelo Ollama, sem internet.", "De graça"),
       ("ui-key-round", "Sua chave de API", "Para quem prefere pagar por uso.", "Opcional"))
LOCAL = (("Conversas e memória", "Em um banco no seu computador."),
         ("Senhas e acessos", "No cofre do sistema, nunca no banco."),
         ("O que vai para a IA", "Só o que o agente precisa ler. Com modelos do Ollama no seu computador, a conversa não sai dele."),
         ("Comandos de terminal", "Podem alcançar arquivos fora do projeto. Leia antes de aprovar."))
COMANDOS = ("git clone https://github.com/davimatosms/cubetrail.git", "cd cubetrail", "(cd web && npm install && npm run build)", "go build -o bin/ade ./cmd/ade", "./bin/ade")


def ler_marca(nome):
    svg = open(os.path.join(AQUI, "..", "marca", nome)).read()
    return re.search(r"<defs>(.*?)</defs>", svg, re.S).group(1), svg[svg.index("</defs>") + 7:svg.rindex("</svg>")]


ICONE_DEFS, ICONE = ler_marca("cubetrail-icone.svg")
_, LOGO = ler_marca("cubetrail-logo-escuro.svg")
LOGO = re.sub(r'<rect id="fundo" width="1760"[^>]*/>', "", LOGO, count=1)


def selo(app, cor, x, y, l):
    return r(x, y, l, l, "#FFFFFF", l * .27, nome="selo") + icone("app-" + app, x + l * .22, y + l * .22, l * .56, cor)


def quebra(txt, larg, tam):
    """Quebra de linha aproximada, pela largura média da Inter."""
    linhas, atual = [], ""
    for p in txt.split():
        if atual and len(atual + " " + p) * tam * 0.52 > larg:
            linhas.append(atual); atual = p
        else:
            atual = (atual + " " + p).strip()
    return linhas + [atual]


def par(x, y, txt, larg, tam=17, cor=FRACO, alt=1.55, peso=400, anc=None):
    kw = {"anc": anc} if anc else {}
    ls = quebra(txt, larg, tam)
    return "".join(t(x, y + k * tam * alt, l, tam, cor, peso, **kw) for k, l in enumerate(ls)), y + (len(ls) - 1) * tam * alt


def pilula(x, y, w, txt, cheia=True, h=48):
    return r(x, y, w, h, TEXTO if cheia else "#2A2A2A", h / 2, nome="botao") + t(x + w / 2, y + h / 2 + 5, txt, 15, "#111111" if cheia else TEXTO, 600, anc="middle")


def cena(k, x, y, w):
    """Pedaço da interface que ilustra cada passo. Devolve o desenho e a altura."""
    if k == 0:
        return r(x, y, w, 52, "#1C66EE", 24, nome="balao") + t(x + 20, y + 32, "Limite os passos de cada agente.", 15, "#FFFFFF"), 52
    if k == 1:
        return r(x, y, w, 60, CARTAO, 18, LINHA, nome="tarefa") + mascote("arquiteto", x + 16, y + 14, 32) + t(x + 62, y + 36, "Tarefa passada ao Coder", 14, TEXTO, 500), 60
    if k == 2:
        s = r(x, y, w, 134, CARTAO, 18, LINHA, nome="mudanca") + t(x + 18, y + 28, "internal/guard.go", 13, FRACO, 400, "Menlo")
        for j, (sinal, cor, linha) in enumerate((("-", "#FF8FA3", "const maxSteps = 0"), ("+", VERDE, "const maxSteps = 8"), ("+", VERDE, "if step >= maxSteps {"))):
            s += r(x + 1, y + 42 + j * 27, w - 2, 27, cor, 0, a=.12, nome="linha") + t(x + 18, y + 60 + j * 27, sinal + " " + linha, 13, TEXTO, 400, "Menlo")
        return s, 134
    if k == 3:
        s = r(x, y, w, 112, CARTAO, 18, LINHA, nome="aprovacao") + f'<circle id="{nid("espera")}" cx="{x+22}" cy="{y+30}" r="4.5" fill="{ACAO}"/>' + t(x + 36, y + 35, "Posso alterar o guard.go?", 15, TEXTO, 600)
        m = (w - 48) / 2
        return s + pilula(x + 18, y + 56, m, "Aprovar", True, 40) + pilula(x + 30 + m, y + 56, m, "Recusar", False, 40), 112
    txt = "Nada para corrigir." if k == 4 else "Todos os testes passaram."
    return r(x, y, w, 52, "#242424", 24, nome="balao") + t(x + 20, y + 32, txt, 15, TEXTO), 52


def rastro(x, y1, y2, esp):
    return f'<rect id="{nid("rastro")}" x="{x-esp/2}" y="{y1}" width="{esp}" height="{y2-y1}" rx="{esp/2}" fill="url(#rastro)"/>'


def no(ag, x, y, l):
    """Ponto do rastro: o mascote, ou um círculo quando a vez é da pessoa."""
    if ag in (None, "voce"):
        cor = TEXTO if ag is None else ACAO
        return f'<circle id="{nid("voce")}" cx="{x}" cy="{y+l/2}" r="{l*.24}" fill="{PRETO}" stroke="{cor}" stroke-width="{l*.07}"/>'
    return mascote(ag, x - l / 2, y, l)


def tela_do_app(x, y, larg):
    e = larg / 1440
    return (r(x - 1, y - 1, larg + 2, 900 * e + 2, PRETO, 18, LINHA, nome="moldura") +
            f'<g id="tela-do-app" transform="translate({x} {y}) scale({e})">{lateral("coder")}{conversa()}{trabalho()}</g>')


def desktop():
    X, L = 120, 1200
    s = f'<g id="Topo"><g id="logo" transform="translate(110 18) scale(0.13)">{LOGO}</g>'
    for k, (nome, x) in enumerate((("Como funciona", 860), ("Sua IA", 1000), ("Seus dados", 1080))):
        s += t(x, 60, nome, 15, FRACO, 500)
    s += pilula(1200, 34, 120, "GitHub", False, 42) + "</g>"
    s += '<g id="Abertura">' + t(X, 254, "Uma equipe de IA.", 84, TEXTO, 700) + t(X, 346, "A palavra final é sua.", 84, TEXTO, 700)
    p, y = par(X, 408, "O CubeTrail põe agentes para planejar, escrever e revisar o código do seu projeto, no seu computador. Antes de mudar um arquivo, eles pedem sua aprovação.", 620, 20)
    s += p + pilula(X, y + 40, 168, "Ver no GitHub") + pilula(X + 184, y + 40, 164, "Como instalar", False)
    s += t(X, y + 122, "Gratuito e de código aberto. Ainda sem instalador: por enquanto, é preciso compilar.", 14, FRACO)
    s += "</g>"
    Y = 730
    s += '<g id="Produto">' + "".join(mascote(ag, 860 + k * 112, Y - 84, 92) for k, ag in enumerate(NOMES)) + tela_do_app(X, Y, L) + "</g>"
    y = Y + 750 + 170
    s += '<g id="Rastro">' + t(X, y, "Siga uma tarefa", 52, TEXTO, 700)
    p, _ = par(X, y + 46, "Do pedido ao commit, você vê quem está com o trabalho.", 700, 19)
    s += p
    y0 = y + 130
    s += rastro(X + 48, y0 + 40, y0 + 5 * 210 + 40, 6)
    for k, (ag, titulo, (txt,)) in enumerate(PASSOS):
        yy = y0 + k * 210
        c, h = cena(k, 860, 0, 460)
        s += no(ag, X + 48, yy, 88) + t(X + 150, yy + 38, titulo, 28, TEXTO, 600)
        p, _ = par(X + 150, yy + 72, txt, 440, 17)
        s += p + f'<g id="{nid("cena")}" transform="translate(0 {yy+48-h/2})">{c}</g>'
    y = y0 + 6 * 210 + 120
    s += '</g><g id="IA">' + t(X, y, "Use a IA que você já tem", 52, TEXTO, 700)
    y += 56
    for k, (ic, nome, txt, preco) in enumerate(IAS):
        yy = y + k * 104
        s += r(X, yy, L, 1, LINHA, nome="divisa") + icone(ic, X, yy + 40, 26, TEXTO) + t(X + 56, yy + 60, nome, 24, TEXTO, 600) + t(X + 420, yy + 60, txt, 17, FRACO) + t(X + L, yy + 60, preco, 17, TEXTO, 500, anc="end")
    y += 3 * 104
    s += r(X, y, L, 1, LINHA, nome="divisa") + "</g>"
    y += 170
    s += '<g id="Apps">' + t(X, y, "Seus apps entram", 44, TEXTO, 700) + t(X, y + 52, "na conversa", 44, TEXTO, 700)
    p, _ = par(X, y + 98, "Conecte por MCP. Cada app começa bloqueado, e você escolhe qual agente pode usar.", 460, 17)
    s += p
    for k, (app, cor) in enumerate(APPS):
        s += selo(app, cor, X + (k % 5) * 88, y + 180 + (k // 5) * 88, 68)
    s += t(760, y, "Tarefas com", 44, TEXTO, 700) + t(760, y + 52, "hora marcada", 44, TEXTO, 700)
    p, _ = par(760, y + 98, "Os agentes trabalham sozinhos enquanto o CubeTrail está aberto. Se precisarem de você, esperam.", 500, 17)
    s += p
    for k, (ag, nome, quando) in enumerate((("devops", "Rodar todos os testes", "todo dia às 18:00"), ("revisor", "Revisar o código novo", "dias úteis às 9:00"))):
        s += r(760, y + 180 + k * 82, 560, 70, CARTAO, 18, LINHA, nome="tarefa") + mascote(ag, 776, y + 194 + k * 82, 42) + t(834, y + 211 + k * 82, nome, 15, TEXTO, 600) + t(834, y + 232 + k * 82, f"{NOMES[ag]}, {quando}", 13, FRACO)
    y += 180 + 156 + 180
    s += '</g><g id="Dados">' + t(X, y, "Fica no seu computador", 52, TEXTO, 700)
    for k, (nome, txt) in enumerate(LOCAL):
        xx, yy = X + (k % 2) * 640, y + 76 + (k // 2) * 118
        p, _ = par(xx, yy + 32, txt, 500, 17)
        s += t(xx, yy, nome, 20, TEXTO, 600) + p
    y += 76 + 236 + 90
    s += f'</g><g id="Instalar">{r(X, y, L, 430, PAINEL, 28, LINHA, nome="painel")}'
    s += f'<g id="mascote-oficial" transform="translate({X+56} {y+72}) scale({230/1024})">{ICONE}</g>'
    s += t(X + 346, y + 96, "Experimente agora", 40, TEXTO, 700) + t(X + 346, y + 132, "Precisa do Go 1.27 e do Node.js 26, ou mais novos.", 16, FRACO)
    s += r(X + 346, y + 164, 798, 196, PRETO, 16, LINHA, nome="comandos") + "".join(t(X + 370, y + 200 + k * 34, c, 14, TEXTO, 400, "Menlo") for k, c in enumerate(COMANDOS))
    y += 430 + 80
    s += '</g><g id="Rodape">' + r(X, y, L, 1, LINHA, nome="divisa") + t(X, y + 46, "CubeTrail, licença MIT", 14, FRACO) + t(X + L, y + 46, "As marcas citadas pertencem aos seus donos, sem vínculo com o CubeTrail.", 14, FRACO, anc="end") + "</g>"
    return s, 1440, round(y + 100)


def celular():
    X, L = 20, 350
    s = f'<g id="Topo"><g id="logo" transform="translate(12 8) scale(0.105)">{LOGO}</g>' + pilula(278, 24, 92, "GitHub", False, 38) + "</g>"
    s += '<g id="Abertura">' + "".join(t(X, 156 + k * 48, l, 44, TEXTO, 700) for k, l in enumerate(("Uma equipe", "de IA. A palavra", "final é sua.")))
    p, y = par(X, 298, "O CubeTrail põe agentes para planejar, escrever e revisar o código do seu projeto, no seu computador. Antes de mudar um arquivo, eles pedem sua aprovação.", L, 17)
    s += p + pilula(X, y + 32, L, "Ver no GitHub") + pilula(X, y + 92, L, "Como instalar", False)
    p, y = par(X, y + 170, "Gratuito e de código aberto. Ainda sem instalador: por enquanto, é preciso compilar.", L, 14)
    s += p + "</g>"
    Y = y + 110
    s += '<g id="Produto">' + "".join(mascote(ag, X + 118 + k * 58, Y - 45, 50) for k, ag in enumerate(NOMES)) + tela_do_app(X, Y, L) + "</g>"
    y = Y + 219 + 100
    s += '<g id="Rastro">' + t(X, y, "Siga uma tarefa", 34, TEXTO, 700)
    p, y = par(X, y + 34, "Do pedido ao commit, você vê quem está com o trabalho.", L, 16)
    s += p
    y += 48
    blocos, y1 = "", y + 20
    for k, (ag, titulo, (txt,)) in enumerate(PASSOS):
        ultimo = y
        blocos += no(ag, X + 24, y, 48) + t(X + 68, y + 31, titulo, 20, TEXTO, 600)
        p, yy = par(X + 68, y + 58, txt, 282, 15)
        c, h = cena(k, X + 68, yy + 20, 282)
        blocos += p + c
        y = yy + 20 + h + 44
    s += rastro(X + 24, y1, ultimo + 20, 4) + blocos + '</g><g id="IA">'
    y += 50
    s += t(X, y, "Use a IA que", 34, TEXTO, 700) + t(X, y + 40, "você já tem", 34, TEXTO, 700)
    y += 70
    for ic, nome, txt, preco in IAS:
        s += r(X, y, L, 1, LINHA, nome="divisa") + t(X, y + 38, nome, 19, TEXTO, 600) + t(X + L, y + 38, preco, 14, TEXTO, 500, anc="end")
        p, yy = par(X, y + 64, txt, L, 15)
        s += p
        y = yy + 28
    s += '</g><g id="Apps">'
    y += 80
    s += t(X, y, "Seus apps entram", 34, TEXTO, 700) + t(X, y + 40, "na conversa", 34, TEXTO, 700)
    p, y = par(X, y + 76, "Conecte por MCP. Cada app começa bloqueado, e você escolhe qual agente pode usar.", L, 16)
    s += p
    for k, (app, cor) in enumerate(APPS):
        s += selo(app, cor, X + (k % 5) * 73, y + 28 + (k // 5) * 73, 58)
    y += 28 + 146 + 80
    s += t(X, y, "Tarefas com", 34, TEXTO, 700) + t(X, y + 40, "hora marcada", 34, TEXTO, 700)
    p, y = par(X, y + 76, "Os agentes trabalham sozinhos enquanto o CubeTrail está aberto. Se precisarem de você, esperam.", L, 16)
    s += p
    for k, (ag, nome, quando) in enumerate((("devops", "Rodar todos os testes", "todo dia às 18:00"), ("revisor", "Revisar o código novo", "dias úteis às 9:00"))):
        s += r(X, y + 26 + k * 80, L, 68, CARTAO, 18, LINHA, nome="tarefa") + mascote(ag, X + 14, y + 40 + k * 80, 40) + t(X + 68, y + 56 + k * 80, nome, 15, TEXTO, 600) + t(X + 68, y + 76 + k * 80, f"{NOMES[ag]}, {quando}", 13, FRACO)
    y += 26 + 160 + 80
    s += '</g><g id="Dados">' + t(X, y, "Fica no seu", 34, TEXTO, 700) + t(X, y + 40, "computador", 34, TEXTO, 700)
    y += 90
    for nome, txt in LOCAL:
        p, yy = par(X, y + 27, txt, L, 15)
        s += t(X, y, nome, 17, TEXTO, 600) + p
        y = yy + 46
    y += 30
    s += f'</g><g id="Instalar"><g id="mascote-oficial" transform="translate({X} {y}) scale({96/1024})">{ICONE}</g>'
    s += t(X, y + 148, "Experimente agora", 34, TEXTO, 700)
    p, yy = par(X, y + 180, "Precisa do Go 1.27 e do Node.js 26, ou mais novos.", L, 15)
    s += p + f'<clipPath id="corte-comandos"><rect x="{X}" y="{yy+24}" width="{L}" height="190" rx="16"/></clipPath>'
    s += r(X, yy + 24, L, 190, PAINEL, 16, LINHA, nome="comandos") + '<g id="linhas" clip-path="url(#corte-comandos)">' + "".join(t(X + 16, yy + 58 + k * 32, c, 12, TEXTO, 400, "Menlo") for k, c in enumerate(COMANDOS)) + "</g>"
    y = yy + 24 + 190 + 60
    s += '</g><g id="Rodape">' + r(X, y, L, 1, LINHA, nome="divisa") + t(X, y + 36, "CubeTrail, licença MIT", 13, FRACO)
    p, y = par(X, y + 60, "As marcas citadas pertencem aos seus donos, sem vínculo com o CubeTrail.", L, 13)
    return s + p + "</g>", 390, round(y + 40)


def salva(arquivo, corpo, w, h):
    defs = ICONE_DEFS + "".join(f'<linearGradient id="g{a}" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="{c}"/><stop offset="1" stop-color="{d}"/></linearGradient>' for a, (c, d) in AGENTES.items())
    cores = (TEXTO, AGENTES["arquiteto"][0], AGENTES["coder"][0], ACAO, AGENTES["revisor"][0], AGENTES["devops"][0])
    defs += '<linearGradient id="rastro" x1="0" y1="0" x2="0" y2="1">' + "".join(f'<stop offset="{k/5}" stop-color="{c}"/>' for k, c in enumerate(cores)) + "</linearGradient>"
    open(os.path.join(AQUI, arquivo), "w").write(f'<svg xmlns="http://www.w3.org/2000/svg" width="{w}" height="{h}" viewBox="0 0 {w} {h}"><defs>{defs}</defs>{r(0, 0, w, h, PRETO, nome="pagina")}{corpo}</svg>')


if __name__ == "__main__":
    salva("landing-desktop.svg", *desktop())
    salva("landing-celular.svg", *celular())
