"""Gera os três passos do primeiro uso, 1440x900 cada. Uso: python3 gerador_primeiro_uso.py"""
import os, re
from gerador_conversa_v2 import AQUI, t, r, check, icone, mascote, tela, nid, NOMES, TEXTO, FRACO, VERDE
from gerador_configuracoes import selo_ui, estado
from gerador_plugins import botao
C, X, L = 720, 440, 560
MARCA = open(os.path.join(AQUI, "..", "marca", "cubetrail-icone.svg")).read()
MARCA_DEFS = re.search(r"<defs>(.*?)</defs>", MARCA, re.S).group(1)
MARCA_CORPO = MARCA[MARCA.index("</defs>") + 7:MARCA.rindex("</svg>")]


def base(passo, titulo, sub, y):
    s = "".join(f'<circle id="{nid("janela")}" cx="{24+k*20}" cy="26" r="6" fill="{c}"/>' for k, c in enumerate(("#FF5F57", "#FEBC2E", "#28C840")))
    s += t(C, y, titulo, 32, TEXTO, 600, anc="middle") + t(C, y + 36, sub, 16, FRACO, anc="middle")
    larg = [28 if k == passo else 8 for k in range(3)]
    x = C - (sum(larg) + 16) / 2
    for k, w in enumerate(larg):
        s += r(x, 832, w, 8, TEXTO if k == passo else "#444444", 4, nome="passo")
        x += w + 8
    return s


def grande(x, y, w, txt, claro=True):
    return r(x, y, w, 48, TEXTO if claro else "#242424", 24, nome="botao") + t(x + w / 2, y + 30, txt, 15, "#111111" if claro else TEXTO, 600, anc="middle")


def pasta():
    s = base(0, "Boas-vindas ao CubeTrail", "Em qual projeto seus agentes vão trabalhar?", 350)
    s += f'<g id="marca" transform="translate({C-76} 134) scale({152/1024})">{MARCA_CORPO}</g>'
    s += r(X, 432, L, 88, "#161616", 20, "#2A2A2A", nome="cartao-pasta") + selo_ui("ui-folder", X + 22, 458)
    s += t(X + 76, 470, "~/projetos/cubetrail", 14, TEXTO, 500, "Menlo") + estado(X + 76, 494, "Projeto Git encontrado", True) + botao(X + L - 138, 459, 116, "Trocar pasta")
    s += grande(X, 544, L, "Continuar")
    return s + t(C, 624, "Eles pedem sua aprovação antes de alterar arquivos ou rodar comandos.", 13, FRACO, anc="middle")


def conectar():
    s = base(1, "Conecte uma IA", "Uma já basta para começar. Dá para mudar depois.", 180)
    for k, (ic, nome, desc, sit, ok, acao, w) in enumerate((("ui-terminal", "Claude Code", "Usa seu plano Claude", "Instalado, falta entrar na conta", False, "Abrir login", 112),
                                                            ("ui-message-circle", "ChatGPT", "Usa seu plano Plus ou Pro", "", False, "Entrar com ChatGPT", 168),
                                                            ("ollama", "Ollama", "De graça, roda no próprio Mac", "Pronto, 2 modelos instalados", True, "", 0))):
        y = 264 + k * 104
        s += r(X, y, L, 92, "#161616", 20, VERDE if ok else "#2A2A2A", nome="cartao-ia", esp=1.5 if ok else 1)
        s += selo_ui(ic, X + 22, y + 28) if ic.startswith("ui-") else r(X + 22, y + 28, 36, 36, "#FFFFFF", 10, nome="selo-ollama") + icone("app-ollama", X + 30, y + 36, 20, "#111111")
        dy = 0 if sit else 9
        s += t(X + 76, y + 32 + dy, nome, 15, TEXTO, 600) + t(X + 76, y + 53 + dy, desc, 13, FRACO) + (estado(X + 76, y + 74, sit, ok) if sit else "")
        s += check(X + L - 40, y + 46) if ok else botao(X + L - 22 - w, y + 29, w, acao, True)
    s += t(C, 606, "Prefiro usar uma chave de API", 14, TEXTO, 500, anc="middle")
    return s + grande(X, 640, 160, "Voltar", False) + grande(X + 172, 640, L - 172, "Continuar")


def equipe():
    s = base(2, "Conheça sua equipe", "Você pode ajustar cada um ou criar outros quando quiser.", 180)
    for k, (ag, l1, l2) in enumerate((("arquiteto", "Planeja a solução e", "divide o trabalho"), ("coder", "Escreve e altera", "o código"), ("revisor", "Procura erros antes", "de você aprovar"), ("devops", "Roda testes, builds", "e publicações"))):
        x = 210 + k * 260
        s += r(x, 264, 240, 292, "#161616", 24, TEXTO if k == 0 else "#2A2A2A", nome="cartao-" + ag, esp=1.5 if k == 0 else 1) + mascote(ag, x + 60, 292, 120)
        s += t(x + 120, 456, NOMES[ag], 18, TEXTO, 600, anc="middle") + t(x + 120, 488, l1, 14, FRACO, anc="middle") + t(x + 120, 509, l2, 14, FRACO, anc="middle")
    return s + grande(X, 604, 160, "Voltar", False) + grande(X + 172, 604, L - 172, "Conversar com o Arquiteto")


if __name__ == "__main__":
    tela("primeiro-uso-1-pasta.svg", ("Pasta", pasta()), defs_extra=MARCA_DEFS)
    tela("primeiro-uso-2-ia.svg", ("Conectar", conectar()))
    tela("primeiro-uso-3-equipe.svg", ("Equipe", equipe()))
