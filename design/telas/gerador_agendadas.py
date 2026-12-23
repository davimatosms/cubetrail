"""Gera a tela de tarefas agendadas, 1440x900. Uso: python3 gerador_agendadas.py"""
from gerador_conversa_v2 import t, r, traco, check, icone, mascote, lateral, tela, TEXTO, FRACO, ACAO, VERDE
ATIVAS = (("devops", "Rodar todos os testes", "DevOps, todo dia às 18:00", "Hoje, 18:00", "Ontem, 18:00", True),
          ("revisor", "Revisar o código novo", "Revisor, dias úteis às 9:00", "Amanhã, 9:00", "Hoje, 9:00", True),
          ("arquiteto", "Resumir a agenda da semana", "Arquiteto, toda segunda às 8:00", "Segunda, 8:00", "Ontem, 8:00", True),
          ("coder", "Atualizar as dependências", "Coder, toda terça às 10:00", "Terça, 10:00", "Esperando sua resposta", False))
PAUSADAS = (("devops", "Limpar worktrees antigas", "DevOps, todo domingo às 20:00", "Pausada", "13 de dezembro, 20:00", True),)


def chave(x, y, ligada):
    return (r(x, y, 44, 26, VERDE if ligada else "#3A3A3A", 13, nome="chave")
            + f'<circle id="chave-botao-{x}-{y}" cx="{x+31 if ligada else x+13}" cy="{y+13}" r="10" fill="{"#0E0E0E" if ligada else "#BDBDBD"}"/>')


def linha(y, dados, ligada):
    ag, nome, quando, prox, ult, ok = dados
    x = 300
    s = r(x, y, 1084, 88, "#181818", 18, "#2A2A2A", nome="tarefa") + mascote(ag, x + 20, y + 22, 44)
    s += t(x + 80, y + 40, nome, 15, TEXTO, 600) + t(x + 80, y + 61, quando, 13, FRACO)
    s += t(x + 500, y + 37, "Próxima", 12, FRACO) + t(x + 500, y + 59, prox, 14, TEXTO if ligada else FRACO, 500)
    s += t(x + 690, y + 37, "Última vez", 12, FRACO)
    if ok:
        s += check(x + 690, y + 53) + t(x + 710, y + 59, ult, 14)
    else:
        s += f'<circle id="aviso-{y}" cx="{x+695}" cy="{y+54}" r="4" fill="{ACAO}"/>' + t(x + 710, y + 59, ult, 14, ACAO, 500)
    s += chave(x + 960, y + 31, ligada)
    return s + "".join(f'<circle id="mais-{y}-{k}" cx="{x+1038+k*7}" cy="{y+44}" r="2" fill="{FRACO}"/>' for k in range(3))


def agendadas():
    s = r(252, 8, 1180, 884, "#0E0E0E", 16, nome="painel")
    s += t(300, 66, "Agendadas", 26, TEXTO, 600) + t(300, 94, "Tarefas que seus agentes fazem sozinhos enquanto o CubeTrail está aberto.", 14, FRACO)
    s += r(1240, 46, 144, 40, TEXTO, 20, nome="botao-nova") + traco("M1262 61V71M1257 66H1267", "#111111", 2) + t(1276, 71, "Nova tarefa", 14, "#111111", 600)
    s += t(300, 142, "Ativas", 15, TEXTO, 600) + "".join(linha(158 + k * 100, d, True) for k, d in enumerate(ATIVAS))
    return s + t(300, 594, "Pausadas", 15, TEXTO, 600) + "".join(linha(610 + k * 100, d, False) for k, d in enumerate(PAUSADAS))


if __name__ == "__main__":
    tela("agendadas.svg", ("Lateral", lateral("Agendadas")), ("Agendadas", agendadas()))
