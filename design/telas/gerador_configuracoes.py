"""Gera a tela de Configurações, 1440x900. Uso: python3 gerador_configuracoes.py"""
from gerador_conversa_v2 import t, r, traco, icone, lateral, tela, TEXTO, FRACO, VERDE
from gerador_agendadas import chave
from gerador_plugins import botao
E, D, L = 300, 851, 533


def cartao(x, y, linhas, alt=52):
    s = r(x, y, L, alt * linhas, "#181818", 18, "#2A2A2A", nome="cartao")
    return s + "".join(r(x + 20, y + alt * k, L - 40, 1, "#262626", nome="divisa") for k in range(1, linhas))


def selo_ui(ic, x, y):
    """Selo neutro: sem logos das empresas de IA, que pedem autorização."""
    return r(x, y, 36, 36, "#2B2B2B", 10, nome="selo") + icone(ic, x + 8, y + 8, 20, TEXTO)


def estado(x, y, txt, ligado):
    return (f'<circle id="ligado-{x}-{y}" cx="{x+4}" cy="{y-5}" r="4" fill="{VERDE}"/>' if ligado else "") + t(x + (16 if ligado else 0), y, txt, 13, FRACO)


def caixa(y, alturas):
    s, yy = r(E, y, L, sum(alturas), "#181818", 18, "#2A2A2A", nome="cartao"), y
    for h in alturas[:-1]:
        yy += h
        s += r(E + 20, yy, L - 40, 1, "#262626", nome="divisa")
    return s


def ia(pronto):
    """Coluna da IA. pronto=False mostra o computador sem Claude Code nem Ollama."""
    fim = E + L - 18
    s = t(E, 124, "Suas contas", 15, TEXTO, 600) + caixa(140, [66, 66])
    s += selo_ui("ui-terminal", E + 18, 155) + t(E + 70, 169, "Claude Code", 14, TEXTO, 600) + estado(E + 70, 189, "Conectado, usa seu plano Claude" if pronto else "Não instalado neste Mac", pronto)
    s += botao(fim - 102, 156, 102, "Gerenciar") if pronto else botao(fim - 92, 156, 92, "Instalar", True)
    s += selo_ui("ui-message-circle", E + 18, 221) + t(E + 70, 235, "ChatGPT", 14, TEXTO, 600) + estado(E + 70, 255, "Use seu plano Plus ou Pro", False) + botao(fim - 168, 222, 168, "Entrar com ChatGPT", True)
    s += t(E, 296, "O login acontece na página de cada empresa. O CubeTrail não vê sua senha.", 13, FRACO)
    s += t(E, 344, "No seu Mac", 15, TEXTO, 600)
    if pronto:
        s += caixa(360, [66, 52, 52, 52]) + r(E + 18, 375, 36, 36, "#FFFFFF", 10, nome="selo-ollama") + icone("app-ollama", E + 26, 383, 20, "#111111")
        s += t(E + 70, 389, "Ollama", 14, TEXTO, 600) + estado(E + 70, 409, "Rodando, 2 modelos instalados", True) + botao(fim - 102, 376, 102, "Gerenciar")
        for k, (m, uso, tam) in enumerate((("qwen2.5-coder:7b", "Coder e DevOps", "4,7 GB"), ("llama3.2:3b", "Sem uso", "2,0 GB"))):
            y = 426 + k * 52
            s += t(E + 70, y + 31, m, 13, TEXTO, 400, "Menlo") + t(E + 250, y + 31, uso, 13, FRACO) + t(fim, y + 31, tam, 13, FRACO, anc="end")
        s += icone("ui-download", E + 26, 546, 20, TEXTO) + t(E + 70, 561, "Instalar outro modelo", 14, TEXTO, 500) + traco(f"M{fim-8} 551l5 5l-5 5")
        y = 622
    else:
        s += caixa(360, [118]) + r(E + 18, 378, 36, 36, "#FFFFFF", 10, nome="selo-ollama") + icone("app-ollama", E + 26, 386, 20, "#111111")
        s += t(E + 70, 392, "Ollama não instalado", 14, TEXTO, 600) + t(E + 70, 414, "Roda modelos de IA no próprio Mac, de graça.", 13, FRACO)
        s += t(E + 70, 454, "Depois você escolhe um modelo para baixar.", 13, FRACO) + botao(fim - 130, 432, 130, "Instalar Ollama", True)
        y = 518
    s += t(E, y, "Modelos padrão", 15, TEXTO, 600) + caixa(y + 16, [66, 66])
    for k, (nome, det, mod) in enumerate((("Tarefas simples", "Resumos e triagem", "qwen2.5-coder:7b"), ("Tarefas complexas", "Arquitetura e revisão final", "Claude"))):
        yy = y + 16 + k * 66
        s += t(E + 20, yy + 29, nome, 14, TEXTO, 500) + t(E + 20, yy + 49, det, 13, FRACO) + escolha(fim, yy + 16, mod if pronto else "Escolher", 186)
    y += 164
    s += caixa(y, [66]) + selo_ui("ui-key-round", E + 18, y + 15) + t(E + 70, y + 29, "Chaves de API", 14, TEXTO, 600) + t(E + 70, y + 49, "Opcional, com cobrança por uso: Gemini, xAI e outros", 13, FRACO)
    return s + traco(f"M{fim-8} {y+28}l5 5l-5 5")


def escolha(x_fim, y, txt, larg):
    return r(x_fim - larg, y, larg, 34, "#262626", 10, nome="escolha") + t(x_fim - larg + 14, y + 22, txt, 13, TEXTO, 500) + traco(f"M{x_fim-24} {y+15}l4 4l4 -4")


def configuracoes(pronto):
    s = r(252, 8, 1180, 884, "#0E0E0E", 16, nome="painel") + t(E, 66, "Configurações", 26, TEXTO, 600)
    s += ia(pronto)
    s += t(D, 124, "Projeto", 15, TEXTO, 600) + cartao(D, 140, 1, 66)
    s += t(D + 20, 169, "Pasta do projeto", 14, TEXTO, 500) + t(D + 20, 189, "~/projetos/cubetrail", 12, FRACO, 400, "Menlo") + botao(D + L - 134, 156, 116, "Trocar pasta")
    s += t(D, 250, "Limites", 15, TEXTO, 600) + cartao(D, 266, 3)
    for k, (nome, val) in enumerate((("Passos por turno", "8"), ("Tokens por turno", "20.000"), ("Tamanho da saída de ferramentas", "4.000 letras"))):
        y = 266 + k * 52
        s += t(D + 20, y + 31, nome, 14, TEXTO, 500) + r(D + L - 148, y + 9, 130, 34, "#0E0E0E", 10, "#333333", nome="campo") + t(D + L - 83, y + 31, val, 13, TEXTO, 500, anc="middle")
    s += t(D, 466, "Notificações", 15, TEXTO, 600) + cartao(D, 482, 3)
    for k, (nome, lig) in enumerate((("Quando um agente esperar por mim", True), ("Quando algo der errado", True), ("Quando uma tarefa agendada terminar", False))):
        y = 482 + k * 52
        s += t(D + 20, y + 31, nome, 14, TEXTO, 500) + chave(D + L - 62, y + 13, lig)
    s += t(D, 682, "Aplicativo", 15, TEXTO, 600) + cartao(D, 698, 2, 66)
    s += t(D + 20, 727, "Abrir ao ligar o Mac", 14, TEXTO, 500) + t(D + 20, 747, "Para as tarefas agendadas não perderem o horário", 13, FRACO) + chave(D + L - 62, 718, True)
    return s + t(D + 20, 802, "Idioma", 14, TEXTO, 500) + escolha(D + L - 18, 780, "Português (Brasil)", 172)


if __name__ == "__main__":
    for arq, pronto in (("configuracoes.svg", True), ("configuracoes-sem-ia.svg", False)):
        tela(arq, ("Lateral", lateral("Configurações")), ("Configuracoes", configuracoes(pronto)))
