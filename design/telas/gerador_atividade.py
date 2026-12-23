"""Gera a tela de Atividade (pendências, histórico e uso), 1440x900. Uso: python3 gerador_atividade.py"""
from gerador_conversa_v2 import t, r, traco, check, mascote, lateral, tela, NOMES, TEXTO, FRACO, ACAO
HOJE = (("coder", "Preparou a mudança no guard.go", "14:34"), ("arquiteto", "Passou a tarefa do limite de passos ao Coder", "14:30"), ("coder", "Começou a tarefa agendada: atualizar as dependências", "10:00"),
        ("revisor", "Revisou o código novo e não achou nada para corrigir", "09:00"))
ONTEM = (("devops", "Rodou todos os testes, e todos passaram", "18:00"), ("arquiteto", "Resumiu a agenda da semana", "08:00"))
USO = (("coder", 8420), ("arquiteto", 3180), ("revisor", 2460), ("devops", 0))
CACHE, LOCAL = 10545, 8420
n = lambda v: f"{v:,}".replace(",", ".")


def historico():
    s = r(252, 8, 768, 884, "#0E0E0E", 16, nome="painel-historico") + t(300, 66, "Atividade", 26, TEXTO, 600)
    s += r(812, 44, 160, 36, "#1C1C1C", 18, "#333333", nome="filtro") + t(830, 67, "Todos os agentes", 13) + traco("M946 60L950 64L954 60")
    s += t(300, 124, "Esperando você", 15, ACAO, 600)
    for k, (ag, pedido, detalhe) in enumerate((("coder", "Alterar o guard.go", "Coder, 9 linhas novas e 1 removida"), ("coder", "Rodar go get -u ./...", "Coder, na tarefa de atualizar as dependências"))):
        y = 140 + k * 88
        s += r(300, y, 672, 78, "#181818", 18, "#3A3A3A", nome="pendencia") + mascote(ag, 318, y + 19, 40)
        s += t(374, y + 35, pedido, 15, TEXTO, 600) + t(374, y + 56, detalhe, 13, FRACO)
        s += r(750, y + 21, 98, 36, "#2B2B2B", 18, nome="botao-recusar") + t(799, y + 44, "Recusar", 13, TEXTO, 600, anc="middle")
        s += r(858, y + 21, 98, 36, TEXTO, 18, nome="botao-aprovar") + t(907, y + 44, "Aprovar", 13, "#111111", 600, anc="middle")
    y = 356
    for dia, itens in (("Hoje", HOJE), ("Ontem", ONTEM)):
        s += t(300, y, dia, 15, TEXTO, 600)
        for k, (ag, txt, hora) in enumerate(itens):
            yy = y + 14 + k * 62
            s += (r(364, yy, 608, 1, "#242424", nome="divisa") if k else "") + mascote(ag, 304, yy + 13, 36)
            s += t(364, yy + 28, NOMES[ag], 14, TEXTO, 600) + t(364, yy + 48, txt, 13, FRACO) + t(972, yy + 28, hora, 12, FRACO, anc="end")
        y += 14 + len(itens) * 62 + 34
    return s


def uso():
    total = sum(v for _, v in USO)
    s = r(1032, 8, 400, 884, "#0E0E0E", 16, nome="painel-uso") + t(1064, 66, "Uso", 20, TEXTO, 600)
    s += r(1064, 88, 336, 38, "#1A1A1A", 12, nome="periodo") + r(1067, 91, 110, 32, "#333333", 10, nome="periodo-escolhido")
    for k, p in enumerate(("Hoje", "7 dias", "30 dias")):
        s += t(1122 + k * 111, 112, p, 13, TEXTO if k == 0 else FRACO, 500, anc="middle")
    s += t(1064, 168, "Tokens usados", 13, FRACO) + t(1064, 212, n(total), 40, TEXTO, 600)
    s += t(1064, 240, f"{n(CACHE)} vieram do cache ({round(CACHE/total*100)}%)", 13, FRACO)
    s += r(1064, 268, 336, 1, "#2A2A2A", nome="divisa") + t(1064, 304, "Por agente", 15, TEXTO, 600)
    maior = max(v for _, v in USO)
    for k, (ag, v) in enumerate(USO):
        y = 322 + k * 58
        s += mascote(ag, 1064, y + 4, 34) + t(1112, y + 18, NOMES[ag], 14, TEXTO, 500) + t(1400, y + 18, n(v) if v else "Sem uso", 13, TEXTO if v else FRACO, 500, anc="end")
        s += r(1112, y + 28, 288, 8, "#242424", 4, nome="trilho-" + ag) + (r(1112, y + 28, round(288 * v / maior), 8, "#D6D6D6", 4, nome="barra-" + ag) if v else "")
    s += r(1064, 572, 336, 1, "#2A2A2A", nome="divisa") + t(1064, 608, "Onde rodou", 15, TEXTO, 600)
    for k, (lugar, mod, v) in enumerate((("No seu Mac", "qwen2.5-coder:7b", LOCAL), ("No seu plano", "Claude, pelo Claude Code", total - LOCAL))):
        y = 624 + k * 54
        s += t(1064, y + 18, lugar, 14, TEXTO, 500) + t(1064, y + 37, mod, 12, FRACO) + t(1400, y + 18, n(v), 13, TEXTO, 500, anc="end")
    return s


if __name__ == "__main__":
    tela("atividade.svg", ("Lateral", lateral("Atividade")), ("Historico", historico()), ("Uso", uso()))
