"""Cinco direções para a landing page. Uso: python3 gerador_variacoes.py [a b c d e]"""
import os
import sys

from PIL import Image, ImageChops

from pagina import (AQUI, L, titulo, par, img, pil, dois, logo, topo, apps, terminal, degrade, salva, t, r, icone, nid, larg)

AZUL, TINTA, SUAVE, LARANJA = "#1C66EE", "#101A33", "#5B6785", "#FF9A4A"
IAS = (("ui-message-circle", "Seu plano", "Claude Code ou ChatGPT, com o login oficial de cada um.", "Nos limites do plano"),
       ("ui-download", "Seu computador", "Modelos abertos pelo Ollama, sem internet depois de baixados.", "De graça"),
       ("ui-key-round", "Sua chave de API", "Para quem prefere pagar por uso, direto à empresa.", "Opcional"))
DADOS = (("Conversas e memória", "Em um banco no seu computador."), ("Senhas e acessos", "No cofre do sistema, nunca no banco."),
         ("O que vai para a IA", "A conversa e o que o agente ler. Com Ollama no seu computador, ela não sai dele."),
         ("Comandos de terminal", "Podem alcançar arquivos fora do projeto. Leia antes de aprovar."))
PASSOS = (("logo", "Você pede", "Uma frase basta. Chame um agente pelo nome ou fale com o Arquiteto."),
          ("arquiteto", "O Arquiteto divide", "Ele lê o projeto, decide o caminho e passa cada parte a quem sabe fazer."),
          ("coder", "O Coder escreve", "A mudança aparece pronta ao lado da conversa, linha por linha."),
          ("logo", "Você decide", "De início, nada é gravado sem a sua resposta. Recusou? O agente tenta outro caminho."),
          ("revisor", "O Revisor confere", "Relê o que mudou e procura erros antes de você seguir em frente."),
          ("devops", "O DevOps fecha", "Roda os testes e prepara o commit, só com os arquivos aprovados."))
PAPEIS = (("arquiteto", "Arquiteto", "Planeja e divide", "#6A55F2"), ("coder", "Coder", "Escreve o código", "#2F8BFF"),
          ("revisor", "Revisor", "Procura erros", "#12A189"), ("devops", "DevOps", "Testa e entrega", "#E0478C"))
AVISO = "Gratuito e de código aberto. Ainda sem instalador: por enquanto, é preciso compilar."
MARCAS = "As marcas citadas pertencem aos seus donos, sem vínculo com o CubeTrail."


def cena(k, x, y, w, claro=True):
    """Pedaço da interface de cada passo, em cartão claro ou escuro. Devolve desenho e altura."""
    f, tx, su, bo, ct = ("#FFFFFF", TINTA, SUAVE, "#DCE5F5", "#EEF3FC") if claro else ("#141821", "#F2F2F2", "#9AA3B5", "#2A3040", "#262C3A")
    if k == 0: return r(x, y, w, 58, AZUL, 26, nome="balao") + t(x + 24, y + 36, "Limite os passos de cada agente.", 16, "#FFFFFF", 500), 58
    if k == 1: return r(x, y, w, 66, f, 22, bo, nome="cartao") + f'<circle id="{nid("cor")}" cx="{x+32}" cy="{y+33}" r="9" fill="#6A55F2"/>' + t(x + 54, y + 39, "Tarefa passada ao Coder", 16, tx, 600), 66
    if k == 2:
        s = r(x, y, w, 142, f, 22, bo, nome="cartao") + t(x + 22, y + 32, "internal/guard.go", 13, su, 400, "Menlo")
        for j, (c, l) in enumerate((("#FF6B81", "- const maxSteps = 0"), ("#22B98A", "+ const maxSteps = 8"), ("#22B98A", "+ if step >= maxSteps {"))):
            s += r(x + 1, y + 46 + j * 28, w - 2, 28, c, 0, a=.14, nome="linha") + t(x + 22, y + 65 + j * 28, l, 13, tx, 400, "Menlo")
        return s, 142
    if k == 3:
        m = (w - 56) / 2
        return (r(x, y, w, 126, f, 22, bo, nome="cartao") + f'<circle id="{nid("espera")}" cx="{x+28}" cy="{y+34}" r="6" fill="{LARANJA}"/>' + t(x + 44, y + 40, "Posso alterar o guard.go?", 16, tx, 600)
                + r(x + 22, y + 62, m, 44, AZUL if claro else "#F2F2F2", 22, nome="botao") + t(x + 22 + m / 2, y + 89, "Aprovar", 15, "#FFFFFF" if claro else "#111111", 600, anc="middle")
                + r(x + 34 + m, y + 62, m, 44, ct, 22, nome="botao") + t(x + 34 + m * 1.5, y + 89, "Recusar", 15, tx, 600, anc="middle")), 126
    return r(x, y, w, 58, f, 26, bo, nome="balao") + t(x + 24, y + 36, "Nada para corrigir." if k == 4 else "Todos os testes passaram.", 16, tx, 500), 58


def rodape(y, cor, linha=None):
    return (r(80, y, 1280, 1, linha, nome="linha") if linha else "") + t(80, y + 40, "CubeTrail, licença MIT", 14, cor) + t(1360, y + 40, MARCAS, 14, cor, anc="end")


def expedicao():
    d = degrade("veu", ((0, "#0E4FC4", .55), (1, "#0E4FC4", 0))) + degrade("neve", ((0, "#EAF2FF", 1), (1, "#FFFFFF", 1))) + degrade("noite", ((0, "#2D7BFF", 1), (1, "#0B3FB8", 1)))
    s = img("expedicao", 0, 0, L, 900, opaca=True, q=92) + r(0, 0, L, 460, "url(#veu)", nome="veu") + topo("#FFFFFF", "#CFE6FF")
    s += titulo(80, 206, [[("Uma equipe de IA", "nunito")], [("que sobe ", "nunito"), ("com você.", "frauncesi", "#FFE1B8", 1.02)]], 70)
    s += par(80, 330, 520, "O CubeTrail põe agentes para planejar, escrever e revisar o código do seu projeto, no seu computador.", 18, "#FFFFFF", 1.5, 500)[0] + dois(80, 402, fundo="#0B2F7A")
    s += f'<path id="{nid("neve")}" d="M0 842 C 260 800 420 890 720 862 S 1220 808 1440 858 V 960 H 0 Z" fill="#EAF2FF"/>' + r(0, 940, L, 1900, "url(#neve)", nome="neve")
    y = 1060
    s += titulo(720, y, [[("Do pedido ao commit, ", "nunito"), ("passo a passo", "frauncesi", AZUL)]], 54, TINTA, "middle")
    s += t(720, y + 48, "Você sempre vê quem está com o trabalho.", 19, SUAVE, anc="middle")
    y0, dy = 1230, 292; pts = [(470 if i % 2 == 0 else 970, y0 + i * dy + 96) for i in range(6)]
    c = f"M{pts[0][0]} {pts[0][1]}" + "".join(f" C{a[0]} {a[1]+170} {b[0]} {b[1]-170} {b[0]} {b[1]}" for a, b in zip(pts, pts[1:]))
    s += f'<path id="{nid("rastro")}" d="{c}" fill="none" stroke="#B9D3FF" stroke-width="16" stroke-linecap="round"/><path id="{nid("rastro-ponto")}" d="{c}" fill="none" stroke="#FFFFFF" stroke-width="4" stroke-linecap="round" stroke-dasharray="2 18"/>'
    for i, (ag, n, txt) in enumerate(PASSOS):
        px, py = pts[i]; esq = i % 2 == 0
        s += f'<ellipse id="{nid("sombra")}" cx="{px}" cy="{py+92}" rx="70" ry="13" fill="#9DBBEE" fill-opacity=".45"/>' + img("oi-logo" if ag == "logo" else "pe-" + ag, px - 118, py - 122, 236)
        tx = px + 170 if esq else px - 170 - 400
        s += titulo(tx, py - 58, [[(n, "nunito")]], 32, TINTA, espaco=-.015); p, fy = par(tx, py - 22, 400, txt, 17); s += p + cena(i, tx, fy - 6, 380)[0]
    y = y0 + 6 * dy + 90
    s += titulo(80, y, [[("Use a IA que ", "nunito"), ("você já tem", "frauncesi", AZUL)]], 54, TINTA)
    for i, ((ic, n, txt, selo), (f, f2)) in enumerate(zip(IAS, (("#DDEBFF", "#1C66EE"), ("#D9F6EE", "#0C8C7B"), ("#FFE7D2", "#C65A12")))):
        x = 80 + i * 434
        s += r(x, y + 50, 412, 270, f, 36, nome="cartao") + r(x + 30, y + 80, 56, 56, "#FFFFFF", 18, nome="icone-fundo") + icone(ic, x + 45, y + 95, 26, f2)
        s += titulo(x + 30, y + 186, [[(n, "nunito")]], 28, TINTA, espaco=-.01) + par(x + 30, y + 216, 350, txt, 16)[0] + t(x + 382, y + 113, selo, 14, f2, 600, anc="end")
    y += 420
    s += r(80, y, 846, 400, "#FFFFFF", 36, "#DCE5F5", nome="cartao") + titulo(120, y + 74, [[("Fica no seu computador", "nunito")]], 36, TINTA)
    for i, (n, txt) in enumerate(DADOS):
        X, Y = 120 + (i % 2) * 390, y + 134 + (i // 2) * 124; s += t(X, Y, n, 18, TINTA, 600) + par(X, Y + 28, 350, txt, 16)[0]
    s += r(948, y, 412, 400, "#FFFFFF", 36, "#DCE5F5", nome="cartao") + titulo(984, y + 74, [[("Seus apps entram", "nunito")], [("na conversa", "nunito")]], 32, TINTA) + par(984, y + 146, 340, "Conecte por MCP e escolha qual agente pode usar cada um.", 16)[0] + apps(984, y + 220, 56, 14, fundo="#EFF4FD")
    y += 480
    s += r(40, y, 1360, 480, "url(#noite)", 48, nome="chamada") + titulo(110, y + 110, [[("Pronto para ", "nunito"), ("a subida?", "frauncesi", "#FFE1B8")]], 58)
    s += terminal(110, y + 168, 620) + img("oi-logo", 890, y + 20, 440)
    s += t(110, y + 434, "Precisa do Git, do Go 1.27 e do Node.js 26, ou mais novos.", 15, "#D6E5FF") + t(110, y + 458, "Ainda sem instalador: por enquanto, é preciso compilar.", 15, "#D6E5FF") + rodape(y + 520, SUAVE)
    salva("a-expedicao", y + 600, s, d, "#FFFFFF")


def cume():
    d = degrade("ceu", ((0, "#0B2F8F", .45), (1, "#0B2F8F", 0))) + degrade("pe", ((0, "#FFFFFF", 0), (1, "#FFFFFF", 1)))
    s = img("cume", 0, 0, L, 1040, opaca=True, q=92) + r(0, 0, L, 420, "url(#ceu)", nome="ceu") + topo("#FFFFFF", "#FFFFFF")
    s += titulo(720, 176, [[("Grandes projetos ", "interl"), ("em boa companhia.", "serifai", None, 1.13)], [("Uma equipe de IA no seu computador.", "interl")]], 58, anc="middle", altura=1.16, espaco=-.04)
    b, w = pil(0, 0, "Ver no GitHub", "#FFFFFF", TINTA, 58, 16, 54); s += pil(720 - w / 2, 286, "Ver no GitHub", "#FFFFFF", TINTA, 58, 16, 54)[0]
    s += t(720, 370, AVISO, 15, "#FFFFFF", 500, anc="middle") + r(0, 1040, L, 3200, "#FFFFFF", nome="branco")
    y = 1140; s += pil(720 - 80, y, "SUA EQUIPE", "#F2F4F8", TINTA, 40, 12, w=160)[0]
    s += titulo(720, y + 116, [[("Conheça quem ", "interl"), ("caminha", "serifai", None, 1.13)], [("ao seu lado", "serifai", None, 1.13)]], 62, TINTA, "middle", 1.1, -.045)
    y += 250; ordem = (("logo", "Você", "Dá a palavra final", 246, 330), ("arquiteto", "Arquiteto", "Planeja e divide", 290, 400), ("coder", "Coder", "Escreve o código", 352, 480), ("revisor", "Revisor", "Procura erros", 290, 400), ("devops", "DevOps", "Testa e entrega", 246, 330))
    x = 720 - (sum(o[3] for o in ordem) - 4 * 18) / 2 - 36
    pos = []
    for ag, n, f, w, h in ordem: pos.append((x, y + (480 - h) / 2, ag, n, f, w, h)); x += w + 0
    for i in (0, 4, 1, 3, 2):
        X, Y, ag, n, f, w, h = pos[i]; k = w / 352
        s += img("ret-" + ag, round(X), round(Y), w, h, raio=round(34 * k)) + r(X + 12 * k, Y + h - 118 * k, w - 24 * k, 106 * k, "#FFFFFF", 26 * k, a=.94, nome="placa")
        s += titulo(X + 34 * k, Y + h - 70 * k, [[(n, "interl")]], 27 * k, TINTA, espaco=-.03) + t(X + 34 * k, Y + h - 40 * k, f, round(16 * k, 1), SUAVE)
    y += 560
    for dx, ic in ((-120, "M8 -7 L-1 0 L8 7"), (120, "M-8 -7 L1 0 L-8 7")): s += f'<circle id="{nid("seta")}" cx="{720+dx}" cy="{y}" r="25" fill="none" stroke="{TINTA}" stroke-width="1.4"/><path id="{nid("seta")}" transform="translate({720+dx} {y})" d="{ic}" fill="none" stroke="{TINTA}" stroke-width="1.6"/>'
    s += t(720, y + 6, "Veja a equipe", 16, TINTA, 500, anc="middle")
    y += 150; s += pil(80, y, "COMO FUNCIONA", "#F2F4F8", TINTA, 40, 12, w=170)[0]
    s += par(760, y + 26, 600, "Você pede com uma frase. O Arquiteto divide, o Coder escreve, o Revisor confere e o DevOps testa. Antes de mudar um arquivo, eles pedem sua aprovação.", 23, TINTA, 1.4)[0]
    y += 190
    s += r(80, y, 412, 480, "#0B1226", 34, nome="cartao") + titulo(114, y + 82, [[("Nada muda sem", "interl")], [("o seu sim", "serifai", None, 1.13)]], 38, "#FFFFFF", altura=1.12, espaco=-.035)
    s += par(114, y + 166, 344, "Escolha, para cada agente, o que ele faz sozinho e o que precisa pedir.", 16, "#A9B4CE")[0]
    for i, (n, on) in enumerate((("Ler arquivos", 1), ("Alterar arquivos", 0), ("Rodar comandos", 0))):
        Y = y + 268 + i * 62; s += r(114, Y, 344, 50, "#FFFFFF", 25, a=.08, nome="linha") + t(136, Y + 31, n, 15, "#FFFFFF", 500) + t(436, Y + 31, "Permitir" if on else "Pedir antes", 14, "#5FE0B0" if on else LARANJA, 600, anc="end")
    s += img("cume", 514, y, 412, 480, raio=34, corte=(.43, .41, .80, 1)) + r(534, y + 20, 372, 54, "#FFFFFF", 27, a=.9, nome="placa") + t(720, y + 53, "Sempre em equipe", 16, TINTA, 600, anc="middle")
    s += r(948, y, 412, 480, "#F2F4F8", 34, nome="cartao") + titulo(982, y + 82, [[("Use a IA", "interl")], [("que você já tem", "serifai", None, 1.13)]], 38, TINTA, altura=1.12, espaco=-.035)
    for i, (ic, n, txt, selo) in enumerate(IAS): Y = y + 190 + i * 92; s += r(982, Y - 22, 344, 1, "#D8DEEA", nome="linha") + t(982, Y + 12, n, 17, TINTA, 600) + t(1326, Y + 12, selo, 14, AZUL, 600, anc="end") + t(982, Y + 38, ("Claude Code ou ChatGPT", "Modelos abertos pelo Ollama", "Para pagar por uso")[i], 15, SUAVE)
    y += 610
    s += titulo(80, y, [[("Seus dados ", "interl"), ("ficam com você", "serifai", None, 1.13)]], 50, TINTA, espaco=-.045)
    for i, (n, txt) in enumerate(DADOS): X = 80 + i * 326; s += r(X, y + 50, 302, 1, "#D8DEEA", nome="linha") + t(X, y + 90, n, 18, TINTA, 600) + par(X, y + 120, 290, txt, 16)[0]
    y += 330
    for i, (a, b) in enumerate((("4 agentes", "prontos para começar"), ("10 apps", "para conectar por MCP"), ("8 passos", "por turno, de início"), ("Código aberto", "gratuito, licença MIT"))):
        X = 80 + 160 + i * 320; s += titulo(X, y, [[(a, "interl")]], 46, TINTA, "middle", espaco=-.045) + t(X, y + 38, b, 16, SUAVE, anc="middle")
    y += 130
    s += img("cume", 40, y, 1360, 560, raio=44, corte=(0, .02, 1, .55)) + titulo(720, y + 130, [[("Comece ", "interl"), ("a sua subida", "serifai", None, 1.13)]], 64, "#FFFFFF", "middle", espaco=-.045)
    s += terminal(410, y + 226, 620) + t(720, y + 184, "Precisa do Git, do Go 1.27 e do Node.js 26, ou mais novos.", 15, "#FFFFFF", 500, anc="middle") + rodape(y + 600, SUAVE)
    salva("b-cume", y + 680, s, d)


def cubos():
    d = degrade("fundo", ((0, "#D3E8FF", 1), (1, "#A9D0FF", 1))) + "".join(degrade("s" + a, ((0, c1, 1), (1, c2, 1)), 1) for a, c1, c2 in (("arquiteto", "#E6E0FF", "#B8ACFF"), ("coder", "#D6EAFF", "#8FC3FF"), ("revisor", "#D5F7EE", "#8CE3CF"), ("devops", "#FFE3EE", "#FFB3D0")))
    M = "#0D2F66"
    s = img("letras", 0, 0, L, 800, opaca=True, q=92) + r(40, 28, 116, 44, M, 22, nome="menu") + t(98, 56, "Menu", 15, "#FFFFFF", 600, anc="middle") + pil(1290, 28, "GitHub", "#FFFFFF", M, 44, 15, w=110)[0]
    s += titulo(720, 96, [[("Olá! Nós somos o", "nunito")]], 36, M, "middle") + par(720, 540, 620, "Quatro pinguins que planejam, escrevem e revisam o código do seu projeto, no seu computador. Gratuito e de código aberto.", 18, M, 1.5, 500, "middle")[0]
    s += r(0, 760, L, 3300, "url(#fundo)", 56, nome="painel")
    y = 860; s += titulo(80, y, [[("Nossos cubos", "nunito")]], 52, M) + t(1360, y - 6, "Cada agente mora no seu", 18, M, 500, anc="end")
    y += 50; tx = {a: p for a, _, p in PASSOS}
    for ag, X, Y, w, h, lado in (("coder", 80, 0, 746, 560, 520), ("arquiteto", 850, 0, 510, 560, 440), ("revisor", 80, 584, 510, 560, 440), ("devops", 614, 584, 746, 560, 520)):
        n, f, c = next((p[1], p[2], p[3]) for p in PAPEIS if p[0] == ag)
        s += r(X, y + Y, w, h, f"url(#s{ag})", 44, "#FFFFFF", nome="cubo", esp=5) + img("sala-" + ag, X + (w - lado) / 2 + (110 if w > 600 else 0), y + Y + 14, lado)
        s += r(X + 26, y + Y + h - (152 if w > 600 else 136), 300 if w > 600 else w - 52, 126 if w > 600 else 110, "#FFFFFF", 28, a=.93, nome="placa") + titulo(X + 50, y + Y + h - (104 if w > 600 else 88), [[(n, "nunito")]], 28, M, espaco=-.01) + t(X + 50, y + Y + h - (72 if w > 600 else 56), f, 16, "#3F5E8F")
        if w > 600: s += t(X + 50, y + Y + h - 48, "Mora no cubo " + {"coder": "azul", "devops": "rosa"}[ag], 14, c, 600)
    y += 1144 + 150
    s += titulo(720, y, [[("Você faz o pedido", "nunito")], [("a equipe se organiza", "nunito")], [("e nada muda sem o seu sim.", "nunito")]], 56, M, "middle", 1.32)
    for a, X, Y in (("oi-logo", 1010, y - 78), ("pe-arquiteto", 1030, y - 2), ("pe-coder", 310, y - 2)): s += img(a, X, Y, 96)
    s += dois(720, y + 210, M, "#FFFFFF", anc="middle")
    y += 380; s += titulo(80, y, [[("Diário de uma tarefa", "nunito")]], 52, M); y += 44
    for i, (k, ag, X, w, n, txt) in enumerate(((0, "arquiteto", 80, 412, "1. O pedido", "Uma frase basta. O Arquiteto lê o projeto e divide o trabalho."), (2, "coder", 514, 412, "2. A mudança", "O Coder escreve, e você vê linha por linha antes de valer."), (3, "revisor", 948, 412, "3. A sua decisão", "Aprovou? O Revisor confere e o DevOps testa e fecha."))):
        s += r(X, y, w, 480, "#FFFFFF", 40, nome="cartao") + r(X + 14, y + 14, w - 28, 262, f"url(#s{ag})", 30, nome="palco") + cena(k, X + 44, y + 14 + (262 - (58, 0, 142, 126)[k]) / 2, w - 88)[0]
        s += titulo(X + 34, y + 330, [[(n, "nunito")]], 28, M, espaco=-.01) + par(X + 34, y + 366, w - 68, txt, 17, "#3F5E8F")[0]
    y += 570
    s += titulo(80, y, [[("Use a IA que você já tem", "nunito")]], 52, M); y += 44
    for i, (ic, n, txt, selo) in enumerate(IAS): X = 80 + i * 434; s += r(X, y, 412, 210, "#FFFFFF", 36, a=.72, nome="cartao") + icone(ic, X + 32, y + 32, 30, AZUL) + t(X + 380, y + 53, selo, 15, AZUL, 600, anc="end") + titulo(X + 32, y + 110, [[(n, "nunito")]], 27, M, espaco=-.01) + par(X + 32, y + 142, 350, txt, 16, "#3F5E8F")[0]
    y += 300; H = 580; fim = y + H + 40
    s += r(0, y, L, H + 40, "#0F57B8", nome="mar") + r(80, y + 50, 632, 410, M, 32, nome="bloco") + titulo(116, y + 112, [[("Traga os pinguins para casa", "nunito")]], 32, "#FFFFFF") + terminal(104, y + 138, 584, "#081F47") + t(116, y + 408, "Precisa do Git, do Go 1.27 e do Node.js 26, ou mais novos.", 15, "#A9C8F5") + t(116, y + 432, "Ainda sem instalador: por enquanto, é preciso compilar.", 15, "#A9C8F5")
    s += r(728, y + 50, 306, 410, M, 32, nome="bloco") + titulo(760, y + 112, [[("Fica com você", "nunito")]], 26, "#FFFFFF", espaco=-.01)
    for i, (n, _) in enumerate((DADOS[0], DADOS[1], DADOS[3])): s += t(760, y + 154 + i * 92, n, 16, "#FFFFFF", 600) + par(760, y + 178 + i * 92, 250, _, 15, "#A9C8F5", 1.45)[0]
    s += r(1050, y + 50, 310, 410, M, 32, nome="bloco") + titulo(1082, y + 112, [[("Seus apps", "nunito")]], 26, "#FFFFFF", espaco=-.01) + par(1082, y + 146, 250, "Conecte por MCP e escolha qual agente usa cada um.", 15, "#A9C8F5", 1.45)[0] + apps(1082, y + 212, 50, 14, 4)
    s += rodape(y + 500, "#CFE3FF"); salva("c-cubos", fim, s, d, "#D3E8FF")


def aurora():
    d = degrade("sombra", ((0, "#000000", 0), (1, "#000000", 1))) + degrade("brilho", ((0, "#0E2A3A", 1), (1, "#0A0D14", 1)), 1)
    B, F = "#F5F7FA", "#8E98A8"
    s = img("aurora", 0, 0, L, 900, opaca=True, q=92) + r(0, 640, L, 260, "url(#sombra)", nome="sombra") + topo("#FFFFFF", "#7CC4FF", "#FFFFFF", "#0A0D14")
    s += titulo(720, 182, [[("Uma equipe de IA.", "inter")], [("A palavra final é sua.", "inter")]], 74, "#FFFFFF", "middle", 1.06, -.04) + dois(720, 800, "#FFFFFF", "#0A0D14", anc="middle")
    y = 1060; x = 720
    s += titulo(x, y, [[("Eles planejam, escrevem e revisam.", "inter")], [("Você acompanha cada passo", "inter", "#6E7888")], [("e decide o que muda.", "inter", "#6E7888")]], 52, B, "middle", 1.2, -.035)
    y += 250
    for i, (ag, n, f, c) in enumerate(PAPEIS):
        X = 80 + i * 324; s += r(X, y, 308, 440, "#000000", 30, "#1C222D", nome="cartao") + img("cong-" + ag, X + 1, y + 1, 306, raio=29) + titulo(X + 26, y + 358, [[(n, "inter")]], 25, B, espaco=-.02) + t(X + 26, y + 392, f, 16, F)
    y += 590
    s += titulo(80, y, [[("O trabalho abre", "inter")], [("ao lado da conversa.", "inter", "#6E7888")]], 52, B, altura=1.14, espaco=-.035) + par(860, y - 24, 500, "Você vê a mudança linha por linha. De início, nada é gravado sem a sua resposta. Recusou? O agente tenta outro caminho.", 18, F)[0]
    y += 130; s += r(60, y - 20, 1320, 865, "url(#brilho)", 36, nome="moldura") + img("tela", 80, y, 1280, 800, raio=20) + ""
    y += 960
    s += titulo(80, y, [[("Sua IA,", "inter")], [("do seu jeito.", "inter", "#6E7888")]], 52, B, altura=1.14, espaco=-.035)
    for i, (ic, n, txt, selo) in enumerate(IAS): Y = y - 40 + i * 108; s += r(620, Y, 740, 1, "#222834", nome="linha") + icone(ic, 620, Y + 38, 28, "#5FE0B0") + t(672, Y + 48, n, 21, B, 600) + t(672, Y + 76, txt, 16, F) + t(1360, Y + 48, selo, 15, "#5FE0B0", 600, anc="end")
    y += 400
    s += r(80, y, 632, 380, "#0A0D14", 32, "#1C222D", nome="cartao") + titulo(120, y + 74, [[("Fica no seu computador", "inter")]], 32, B, espaco=-.03)
    for i, (n, txt) in enumerate(DADOS): X, Y = 120 + (i % 2) * 290, y + 132 + (i // 2) * 116; s += t(X, Y, n, 16, B, 600) + par(X, Y + 25, 255, txt, 15, F, 1.45)[0]
    s += r(728, y, 632, 380, "#0A0D14", 32, "#1C222D", nome="cartao") + titulo(768, y + 74, [[("Seus apps, com hora marcada", "inter")]], 32, B, espaco=-.03) + par(768, y + 110, 540, "Conecte por MCP e agende tarefas, que rodam enquanto o CubeTrail está aberto.", 16, F)[0] + apps(768, y + 190, 62, 16)
    y += 520; s += titulo(720, y, [[("Quebre o gelo.", "inter")]], 74, B, "middle", espaco=-.04) + terminal(410, y + 50, 620, "#0A0D14", sinal="#5FE0B0") + r(410, y + 50, 620, 236, "#000000", 22, "#2A3140", 0, nome="borda") + t(720, y + 326, "Precisa do Git, do Go 1.27 e do Node.js 26, ou mais novos. Ainda sem instalador: por enquanto, é preciso compilar.", 15, F, anc="middle")
    s += rodape(y + 420, F, "#1C222D"); salva("d-aurora", y + 500, s, d, "#000000")


def mergulha():
    """Tinge a parte submersa do iceberg e a dissolve no fundo."""
    im = Image.open(os.path.join(AQUI, "img", "iceberg.png")).convert("RGBA"); W, H = im.size; linha = round(H * 4.4 / 13.6)
    tom, alfa = Image.new("RGBA", (W, H)), Image.new("L", (W, H), 255)
    for y in range(linha, H):
        k = (y - linha) / (H - linha)
        tom.paste((round(60 - 45 * k), round(165 - 80 * k), round(240 - 60 * k), round(255 * (.26 + .5 * k))), (0, y, W, y + 1)); alfa.paste(round(255 * min(1, (1 - k) * 1.5)), (0, y, W, y + 1))
    a = ImageChops.multiply(im.getchannel("A"), alfa); im = Image.alpha_composite(im, tom); im.putalpha(a); im.save(os.path.join(AQUI, "img", "iceberg-agua.png"))


def iceberg():
    mergulha()
    A = 4760; ag0 = 760
    d = degrade("ceu", ((0, "#6DB6FF", 1), (1, "#E6F4FF", 1))) + degrade("mar", ((0, "#2C9BE8", 1), (.16, "#1677D2", 1), (.42, "#0B4AA0", 1), (.7, "#062A66", 1), (1, "#02102E", 1))) + degrade("raio", ((0, "#FFFFFF", .20), (1, "#FFFFFF", 0)))
    s = r(0, 0, L, ag0 + 10, "url(#ceu)", nome="ceu") + r(0, ag0, L, A - ag0, "url(#mar)", nome="mar") + topo("#0B2F66", "#1C66EE", "#0B2F66", "#FFFFFF")
    w = 1000; h = round(w * 1626 / 1100); iy = round(ag0 - h * 4.4 / 13.6); ix = 470
    s += img("iceberg-agua", ix, iy, w, h) + img("oi-logo", ix + 400, iy + 6, 190)
    for x, a, b in ((120, 90, 300), (430, 60, 220), (1020, 110, 380), (1290, 50, 200)): s += f'<path id="{nid("raio")}" d="M{x} {ag0} L{x+a} {ag0} L{x+a-160+b} {ag0+1300} L{x-260} {ag0+1300} Z" fill="url(#raio)"/>'
    s += f'<path id="{nid("onda")}" d="M0 {ag0} q60 -12 120 0 t120 0 t120 0 t120 0 t120 0 t120 0 t120 0 t120 0 t120 0 t120 0 t120 0 t120 0" fill="none" stroke="#FFFFFF" stroke-opacity=".85" stroke-width="5"/>'
    N = "#0B2F66"
    s += titulo(80, 226, [[("Você vê a ponta.", "fraunces")], [("A equipe cuida", "frauncesi", "#1C66EE")], [("do resto.", "frauncesi", "#1C66EE")]], 78, N, altura=1.04) + par(80, 432, 440, "Agentes de IA que planejam, escrevem e revisam código no seu computador. Mergulhe quando quiser ver tudo.", 18, "#284B7D", 1.5, 500)[0] + dois(80, 548, "#0B2F66", "#FFFFFF")
    s += r(80, ag0 + 60, 2, 2560, "#FFFFFF", a=.28, nome="profundidade")
    for i in range(27): s += r(80, ag0 + 60 + i * 98.4, 22 if i % 4 == 0 else 11, 2, "#FFFFFF", a=.5, nome="marca")
    for i in range(34): bx, by = (i * 397) % 1300 + 90, ag0 + 90 + (i * 811) % 2620; s += f'<circle id="{nid("bolha")}" cx="{bx}" cy="{by}" r="{3 + i * 7 % 11}" fill="#FFFFFF" fill-opacity=".10" stroke="#FFFFFF" stroke-opacity=".35"/>'
    X = 150; esp = 430
    for i, (ag, n, txt) in enumerate(PASSOS):
        Y = ag0 + 120 + i * esp; s += t(112, Y - 4 - 40, f"{(i+1)*10} m", 14, "#BFE0FF", 600)
        lado = X if i % 2 == 0 or i < 2 else 850
        if i < 3: lado = X
        s += r(lado, Y - 20, 430, (116 + (58, 66, 142, 126, 58, 58)[i]) + 62, "#FFFFFF", 32, "#FFFFFF", .10, nome="vidro") + titulo(lado + 28, Y + 32, [[(n, "fraunces")]], 34, "#FFFFFF", espaco=-.015)
        p, fy = par(lado + 28, Y + 66, 374, txt, 16, "#D3E8FF", 1.5); s += p + cena(i, lado + 28, fy - 4, 374, True)[0]
    for ag, x, y, l in (("arquiteto", 820, ag0 + 470, 250), ("coder", 760, ag0 + 930, 270), ("revisor", 800, ag0 + 1800, 270), ("devops", 420, ag0 + 2230, 260)): s += img("nada-" + ag, x, y, l)
    y = ag0 + 2860
    s += titulo(720, y, [[("No fundo, ", "fraunces"), ("é tudo seu.", "frauncesi", "#7CC4FF")]], 66, "#FFFFFF", "middle")
    for i, (n, txt) in enumerate(DADOS): X = 80 + i * 324; s += r(X, y + 56, 308, 180, "#FFFFFF", 28, "#FFFFFF", .08, nome="vidro") + t(X + 24, y + 100, n, 17, "#FFFFFF", 600) + par(X + 24, y + 128, 262, txt, 15, "#B5D2F5", 1.45)[0]
    y += 256
    for i, (ic, n, txt, selo) in enumerate(IAS): X = 80 + i * 434; s += r(X, y, 412, 168, "#FFFFFF", 28, "#FFFFFF", .08, nome="vidro") + icone(ic, X + 24, y + 26, 26, "#7CC4FF") + t(X + 62, y + 46, n, 18, "#FFFFFF", 600) + t(X + 388, y + 46, selo, 14, "#7CC4FF", 600, anc="end") + par(X + 24, y + 88, 364, txt, 15, "#B5D2F5", 1.45)[0]
    y += 300; s += titulo(80, y + 30, [[("Pronto para", "fraunces")], [("mergulhar?", "frauncesi", "#7CC4FF")]], 72, "#FFFFFF", altura=1.06) + par(80, y + 150, 430, "Precisa do Git, do Go 1.27 e do Node.js 26, ou mais novos. " + AVISO.split(". ")[1], 16, "#B5D2F5")[0] + terminal(640, y - 30, 720, "#010A20")
    s += rodape(y + 300, "#8FB3E0", "#1A3C73"); salva("e-iceberg", y + 380, s, d, "#02102E")


if __name__ == "__main__":
    todas = {"a": expedicao, "b": cume, "c": cubos, "d": aurora, "e": iceberg}
    for k in sys.argv[1:] or todas: todas[k]()
