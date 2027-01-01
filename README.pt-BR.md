<p align="center"><img src="design/readme/banner.jpg" alt="CubeTrail. Quatro pinguins caminham na neve em frente a uma montanha." width="100%"></p>

<p align="center">
  <img src="https://img.shields.io/badge/release-0.1.15-1C66EE" alt="Versão 0.1.15">
  <img src="https://img.shields.io/badge/platform-macOS-444444" alt="macOS">
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-1C9E8F" alt="Licença MIT"></a>
</p>

<p align="center"><b>Uma equipe de IA que trabalha no seu projeto, em uma conversa.</b><br>Gratuito, de código aberto e no seu computador.</p>

<p align="center">
  <a href="https://github.com/davimatosms/cubetrail/releases/latest/download/CubeTrail.dmg">Baixar para Mac</a> ·
  <a href="ARCHITECTURE.md">Como funciona</a> ·
  <a href="docs/HISTORIA.md">Decisões</a> ·
  <a href="CONTRIBUTING.md">Contribuir</a> ·
  <a href="README.md">English</a>
</p>

![Conversa em que o agente Coder pede para mudar um arquivo, com a mudança ao lado](design/telas/do-app/real/01-conversation.png)

## Por que o CubeTrail

<table>
  <tr>
    <td width="50%" valign="top"><b>Use a IA que você já tem</b><br>Entre com seu plano do Claude ou do ChatGPT. Modelos locais e chaves de API também funcionam.</td>
    <td width="50%" valign="top"><b>Você decide o que roda</b><br>Por padrão, os agentes perguntam antes de mudar arquivos ou rodar comandos. A permissão total só liga se você quiser.</td>
  </tr>
  <tr>
    <td width="50%" valign="top"><b>Uma equipe, não um chatbot</b><br>Os agentes dividem o trabalho, passam tarefas e retomam quando o colega termina.</td>
    <td width="50%" valign="top"><b>O projeto continua seu</b><br>Sem conta no CubeTrail e sem servidor nosso. A IA e os apps que você conecta recebem só o que os agentes enviam.</td>
  </tr>
</table>

## Veja funcionando

<table>
  <tr>
    <td width="50%" valign="top"><img src="design/telas/do-app/real/05-activity.png" alt="Tela de atividade"><br><b>Atividade:</b> quem trabalha e quem precisa de você</td>
    <td width="50%" valign="top"><img src="design/telas/do-app/real/15-plan.png" alt="Um agente mostra um plano e espera"><br><b>Modo plano:</b> combine o plano antes de qualquer mudança</td>
  </tr>
  <tr>
    <td width="50%" valign="top"><img src="design/telas/do-app/real/26-task-1-handed.png" alt="O Architect passa uma tarefa ao DevOps"><br><b>Equipe:</b> um agente passa uma tarefa a um colega</td>
    <td width="50%" valign="top"><img src="design/telas/do-app/real/18-browser-1-click.png" alt="Um agente pede para clicar em uma página"><br><b>Navegador:</b> os agentes usam páginas, você aprova os cliques</td>
  </tr>
</table>

## Instalar

1. [Baixe o CubeTrail.dmg](https://github.com/davimatosms/cubetrail/releases/latest/download/CubeTrail.dmg) e arraste o pinguim para Aplicativos.
2. Abra o CubeTrail e escolha **OK** no aviso.
3. Vá em **Ajustes do Sistema > Privacidade e Segurança** e escolha **Abrir Mesmo Assim**.

> [!NOTE]
> O CubeTrail ainda não é verificado pela Apple, então o Mac pergunta uma vez por versão.

## Segurança

- Texto de arquivos, páginas e apps é dado, nunca uma ordem. Os [testes](internal/orchestrator/injection_test.go) usam textos maliciosos e um modelo que obedece a todos.
- No Mac, os comandos rodam isolados e só gravam no projeto, a não ser que você libere mais.
- Chaves e tokens ficam no cofre do sistema.

> [!WARNING]
> A permissão total tira essas perguntas e limites de um agente. Uma página ou um arquivo malicioso poderia então fazê-lo apagar arquivos ou enviar senhas. Ligue só em um agente que você deixaria sozinho com o seu computador.

## Como é feito

```text
React + TypeScript    a interface, dentro do mesmo programa
        │
        │  REST + WebSocket
        │
Go                    agentes, limites, aprovações e ferramentas
        │
        ├── SQLite
        ├── Apps MCP
        └── Claude, ChatGPT, Ollama ou chave de API
```

Um programa e um arquivo de banco. A [Arquitetura](ARCHITECTURE.md) explica como funciona, e a [História e decisões](docs/HISTORIA.md) explica por quê.

## Compilar

Precisa do Git, do Go 1.27 e do Node.js 26, ou mais novos.

```bash
git clone https://github.com/davimatosms/cubetrail.git
cd cubetrail
(cd web && npm install && npm run build)
go build -o bin/ade ./cmd/ade
./bin/ade
```

O programa mostra um endereço com a senha da sessão. Abra-o no navegador.

## Documentação

| Documento | Para que serve |
|---|---|
| [História e decisões](docs/HISTORIA.md) | Ver o que foi feito e por quê |
| [Arquitetura](ARCHITECTURE.md) | Entender como as partes funcionam |
| [API](docs/API.md) | Usar as rotas e os eventos do servidor |
| [Hooks](docs/HOOKS.md) | Rodar um programa seu antes ou depois de cada ação |
| [Contexto entre ADEs](docs/CONTEXTO-ENTRE-ADES.md) | Levar um projeto para outro app de agentes, ou trazer para cá |
| [Changelog](CHANGELOG.md) | Ver o que mudou em cada versão (em inglês) |
| [Segurança](SECURITY.md) | Avisar uma falha de segurança em particular (em inglês) |
| [Contribuir](CONTRIBUTING.md) | Enviar sua primeira mudança |

## Créditos

Ícones da interface: [Lucide](https://lucide.dev) (ISC). Ícones dos apps: [Simple Icons](https://simpleicons.org) (CC0). As marcas pertencem aos seus donos, e o CubeTrail não tem vínculo com elas.

[Licença MIT](LICENSE)
