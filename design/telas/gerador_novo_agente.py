"""Gera a tela de criar agente, 1440x900. Uso: python3 gerador_novo_agente.py"""
from gerador_conversa_v2 import t, r, traco, check, icone, mascote, lateral, tela, AGENTES, ESCURO, ACESSORIO, P, TEXTO, FRACO, VERDE
from gerador_plugins import selo
CAPELO = f'<path d="M300 210V300C400 350 624 350 724 300V210Z" fill="{P}"/><path d="M512 40L880 180L512 320L144 180Z" fill="{P}" stroke="{P}" stroke-width="24" stroke-linejoin="round"/><path d="M820 190V350" stroke="#FFC64A" stroke-width="22" stroke-linecap="round"/><circle cx="820" cy="366" r="28" fill="#FFC64A"/>'
VERDE_LIMA = (("#C2EE62", "#5E9E10"), "#2C4D06")
OPCOES = {"pesquisador": CAPELO, "op-boina": ACESSORIO["arquiteto"], "op-fone": ACESSORIO["coder"], "op-oculos": ACESSORIO["revisor"], "op-capacete": ACESSORIO["devops"]}
for k, a in OPCOES.items():
    AGENTES[k], ESCURO[k], ACESSORIO[k] = *VERDE_LIMA, a
CAMPO, BORDA = "#181818", "#333333"


def rotulo(x, y, s, nota=""):
    return t(x, y, s, 14, TEXTO, 600) + (t(972, y, nota, 12, FRACO, anc="end") if nota else "")


def formulario():
    s = r(252, 8, 768, 884, "#0E0E0E", 16, nome="painel-formulario") + t(300, 66, "Novo agente", 26, TEXTO, 600)
    for x, lab, val in ((300, "Nome", "Pesquisador"), (644, "Função", "Pesquisa e documentação")):
        s += rotulo(x, 112, lab) + r(x, 124, 328, 44, CAMPO, 12, BORDA, nome="campo") + t(x + 16, 151, val, 14)
    s += rotulo(300, 204, "Instruções", "Salvas no SOUL.md do agente") + r(300, 216, 672, 122, CAMPO, 12, BORDA, nome="campo-instrucoes")
    for k, l in enumerate(("Você pesquisa antes de responder e sempre mostra de onde tirou a informação.", "Prefira a documentação oficial. Se não tiver certeza, diga.", "Escreva resumos curtos, em português, com os links no final.")):
        s += t(316, 246 + k * 24, l, 14)
    s += rotulo(300, 374, "Modelo")
    for k, (nome, desc) in enumerate((("No seu Mac", "qwen2.5-coder:7b, pelo Ollama"), ("No seu plano", "Claude, pelo Claude Code"))):
        x, sel = 300 + k * 344, k == 1
        s += r(x, 386, 328, 64, "#1F1F1F" if sel else CAMPO, 12, TEXTO if sel else BORDA, nome="modelo", esp=1.5 if sel else 1)
        s += t(x + 16, 413, nome, 14, TEXTO, 600) + t(x + 16, 434, desc, 13, FRACO)
        s += f'<circle id="opcao-{k}" cx="{x+302}" cy="418" r="9" fill="none" stroke="{TEXTO if sel else "#5A5A5A"}" stroke-width="2"/>' + (f'<circle id="opcao-marcada" cx="{x+302}" cy="418" r="5" fill="{TEXTO}"/>' if sel else "")
    s += rotulo(300, 486, "Apps que pode usar")
    for x, w, app, cor, nome, sel in ((300, 164, "github", "#181717", "GitHub", True), (476, 230, "googlecalendar", "#4285F4", "Google Calendar", False)):
        s += r(x, 498, w, 60, "#1F1F1F" if sel else CAMPO, 14, TEXTO if sel else BORDA, nome="app-" + app, esp=1.5 if sel else 1) + selo(app, cor, x + 8, 506) + t(x + 64, 533, nome, 14, TEXTO, 500)
        s += check(x + w - 30, 528, TEXTO) if sel else ""
    s += r(718, 498, 184, 60, "#0E0E0E", 14, BORDA, nome="conectar-outro") + icone("ui-puzzle", 736, 518, 20) + t(766, 533, "Conectar outro", 14, FRACO, 500)
    s += rotulo(300, 594, "Permissões") + r(300, 606, 672, 156, CAMPO, 14, BORDA, nome="permissoes")
    for k, (acao, livre) in enumerate((("Ler arquivos do projeto", True), ("Alterar arquivos", False), ("Rodar comandos no terminal", False))):
        y = 606 + k * 52
        s += (r(316, y, 640, 1, "#2A2A2A", nome="divisa") if k else "") + t(316, y + 31, acao, 14)
        s += r(692, y + 9, 264, 34, "#0E0E0E", 10, nome="escolha") + r(692 if livre else 806, y + 9, 114 if livre else 150, 34, "#333333", 10, nome="escolhida")
        s += t(749, y + 31, "Permitir", 13, TEXTO if livre else FRACO, 500, anc="middle") + t(881, y + 31, "Pedir aprovação", 13, FRACO if livre else TEXTO, 500, anc="middle")
    s += traco("M303 792L308 797L313 792") + t(324, 799, "Avançado", 14, TEXTO, 500) + t(972, 799, "Até 8 passos por turno, em worktree isolada", 13, FRACO, anc="end")
    s += r(716, 832, 110, 40, "#2B2B2B", 20, nome="botao-cancelar") + t(771, 857, "Cancelar", 14, TEXTO, 600, anc="middle")
    return s + r(838, 832, 134, 40, TEXTO, 20, nome="botao-criar") + t(905, 857, "Criar agente", 14, "#111111", 600, anc="middle")


def aparencia():
    s = r(1032, 8, 400, 884, "#0E0E0E", 16, nome="painel-aparencia") + mascote("pesquisador", 1142, 72, 180)
    s += t(1232, 290, "Pesquisador", 20, TEXTO, 600, anc="middle") + t(1232, 314, "Pesquisa e documentação", 14, FRACO, anc="middle")
    s += r(1100, 340, 264, 42, "#242424", 21, nome="balao") + t(1232, 366, "Oi! O que vamos descobrir hoje?", 14, TEXTO, anc="middle")
    s += t(1064, 450, "Cor", 14, TEXTO, 600)
    for k, (a, b) in enumerate((("#C2EE62", "#5E9E10"), ("#8B7BFF", "#4A3BE0"), ("#4DB5FF", "#1C66EE"), ("#4FE0C0", "#0E9C94"), ("#FF9CC2", "#D8488C"), ("#FF8A80", "#C93434"))):
        cx = 1084 + k * 59
        s += f'<circle id="cor-{k}" cx="{cx}" cy="484" r="17" fill="{b}"/><circle id="cor-luz-{k}" cx="{cx}" cy="484" r="11" fill="{a}"/>'
        s += f'<circle id="cor-escolhida" cx="{cx}" cy="484" r="22" fill="none" stroke="{TEXTO}" stroke-width="2"/>' if k == 0 else ""
    s += t(1064, 552, "Acessório", 14, TEXTO, 600)
    for k, op in enumerate(OPCOES):
        x = 1064 + k * 70
        s += mascote(op, x, 570, 56) + (r(x - 5, 565, 66, 66, "#000000", 22, TEXTO, 0, "acessorio-escolhido", 2) if k == 0 else "")
    return s


if __name__ == "__main__":
    tela("novo-agente.svg", ("Lateral", lateral("")), ("Formulario", formulario()), ("Aparencia", aparencia()))
