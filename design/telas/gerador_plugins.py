"""Gera a tela de Plugins (apps conectados por MCP), 1440x900. Uso: python3 gerador_plugins.py"""
from gerador_conversa_v2 import t, r, traco, icone, mascote, lateral, tela, TEXTO, FRACO, VERDE


def selo(app, cor, x, y):
    return r(x, y, 44, 44, "#FFFFFF", 12, nome="selo-app") + icone("app-" + app, x + 10, y + 10, 24, cor)


def botao(x, y, w, txt, claro=False):
    return r(x, y, w, 34, TEXTO if claro else "#2B2B2B", 17, nome="botao") + t(x + w / 2, y + 22, txt, 13, "#111111" if claro else TEXTO, 600, anc="middle")


def plugins():
    s = r(252, 8, 1180, 884, "#0E0E0E", 16, nome="painel")
    s += t(300, 66, "Plugins", 26, TEXTO, 600) + t(300, 94, "Conecte os apps que seus agentes podem usar.", 14, FRACO)
    s += r(1124, 46, 260, 40, "#1C1C1C", 20, "#333333", nome="busca") + icone("ui-search", 1140, 57, 18) + t(1168, 71, "Buscar app", 14, FRACO)
    s += t(300, 142, "Conectados", 15, TEXTO, 600)
    for k, (app, cor, nome, conta, ags) in enumerate((("github", "#181717", "GitHub", "2 repositórios", ("coder", "revisor", "devops")), ("googlecalendar", "#4285F4", "Google Calendar", "1 agenda", ("arquiteto",)))):
        x, y = 300 + k * 551, 158
        s += r(x, y, 533, 120, "#181818", 18, "#2A2A2A", nome="cartao-" + app) + selo(app, cor, x + 20, y + 18)
        s += t(x + 80, y + 38, nome, 15, TEXTO, 600) + f'<circle id="ligado-{app}" cx="{x+84}" cy="{y+53}" r="4" fill="{VERDE}"/>' + t(x + 96, y + 58, "Conectado, " + conta, 13, FRACO)
        s += botao(x + 411, y + 23, 102, "Gerenciar") + t(x + 20, y + 97, "Quem pode usar", 13, FRACO)
        for j, ag in enumerate(ags):
            s += mascote(ag, x + 132 + j * 34, y + 78, 28)
    s += t(300, 324, "Disponíveis", 15, TEXTO, 600)
    apps = (("slack", "#4A154B", "Slack", "Ler canais e enviar mensagens"), ("notion", "#111111", "Notion", "Consultar e editar páginas"), ("trello", "#0052CC", "Trello", "Acompanhar quadros e cartões"),
            ("googledrive", "#1A73E8", "Google Drive", "Buscar e ler documentos"), ("gmail", "#EA4335", "Gmail", "Ler e preparar e-mails"), ("figma", "#F24E1E", "Figma", "Consultar telas e componentes"),
            ("jira", "#0052CC", "Jira", "Acompanhar tarefas e sprints"), ("linear", "#5E6AD2", "Linear", "Criar e atualizar tarefas"))
    for k in range(9):
        x, y = 300 + (k % 3) * 367, 340 + (k // 3) * 146
        s += r(x, y, 350, 130, "#181818", 18, "#2A2A2A", nome="cartao")
        if k < 8:
            app, cor, nome, desc = apps[k]
            s += selo(app, cor, x + 18, y + 18) + t(x + 76, y + 37, nome, 15, TEXTO, 600) + t(x + 76, y + 57, desc, 13, FRACO) + botao(x + 232, y + 80, 100, "Conectar", True)
        else:
            s += r(x + 18, y + 18, 44, 44, "#2B2B2B", 12, nome="selo-app") + traco(f"M{x+40} {y+31}V{y+49}M{x+31} {y+40}H{x+49}", TEXTO, 2)
            s += t(x + 76, y + 37, "Outro app", 15, TEXTO, 600) + t(x + 76, y + 57, "Usar um servidor MCP próprio", 13, FRACO) + botao(x + 218, y + 80, 114, "Adicionar")
    return s


if __name__ == "__main__":
    tela("plugins.svg", ("Lateral", lateral("Plugins")), ("Plugins", plugins()))
