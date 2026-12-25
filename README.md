<p align="center">
  <img src="design/marca/cubetrail-logo-escuro.png" alt="CubeTrail" width="640">
</p>

<p align="center">Uma equipe de agentes de IA trabalhando no seu projeto, em uma conversa.</p>

O CubeTrail é um ambiente de desenvolvimento com agentes (ADE) que roda no seu computador. Você conversa com agentes especializados, eles dividem o trabalho entre si e pedem sua aprovação antes de alterar arquivos ou rodar comandos.

> **Estado atual:** em desenvolvimento, antes da primeira versão. O servidor e a interface funcionam juntos, e `desktop/macos/build.sh` gera o aplicativo para Mac. Ele ainda não foi publicado: por enquanto, é preciso compilar.

![Conversa com o agente Coder](design/telas/conversa-v2.png)

## O que ele faz

- **Conversar com vários agentes**, cada um com função, instruções, memória e permissões próprias.
- **Mostrar o trabalho ao lado da conversa**, com as mudanças de código prontas para aprovar ou recusar.
- **Usar a IA que você já tem:** seu plano pelo Claude Code ou ChatGPT, ou modelos locais pelo Ollama. Chave de API é opcional.
- **Conectar apps por MCP**, como GitHub, Google Calendar, Slack, Notion e Trello.
- **Rodar tarefas agendadas** enquanto o aplicativo está aberto.

## Segurança

Texto de arquivos, páginas e apps é tratado como dado. Como um modelo pode ser enganado, a proteção não depende dele: ações de risco sempre passam pela sua aprovação ou por uma regra sua. Os testes em `internal/orchestrator/injection_test.go` usam textos maliciosos e um modelo que obedece a todos, e conferem que nada acontece sem o pedido. Para cobrir um ataque novo, acrescente um arquivo em `internal/orchestrator/testdata/injections`.

## A equipe

![Arquiteto, Coder, Revisor e DevOps](design/telas/primeiro-uso-3-equipe.png)

## Telas

Imagens do design, que a interface segue.

| Plugins | Agendadas |
|---|---|
| ![Plugins](design/telas/plugins.png) | ![Agendadas](design/telas/agendadas.png) |
| **Novo agente** | **Atividade** |
| ![Novo agente](design/telas/novo-agente.png) | ![Atividade](design/telas/atividade.png) |
| **Configurações** | **Primeiro uso** |
| ![Configurações](design/telas/configuracoes.png) | ![Primeiro uso](design/telas/primeiro-uso-2-ia.png) |

## Identidade visual

<img src="design/marca/cubetrail-icone.png" alt="Pinguim dentro de um bloco de gelo" width="160">

O mascote é um pinguim congelado em um bloco de gelo. Cada agente é o mesmo pinguim, com cor e acessório próprios.

| Uso | Arquivo |
|---|---|
| Ícone do aplicativo | [`cubetrail-icone.svg`](design/marca/cubetrail-icone.svg) |
| Logo para fundo claro | [`cubetrail-logo-claro.svg`](design/marca/cubetrail-logo-claro.svg) |
| Logo para fundo escuro | [`cubetrail-logo-escuro.svg`](design/marca/cubetrail-logo-escuro.svg) |

| Cor | Valor | Uso |
|---|---|---|
| Preto | `#000000` | Fundo |
| Grafite | `#0E0E0E` | Painéis |
| Branco | `#F2F2F2` | Texto e ação principal |
| Laranja | `#FF9A4A` | Algo espera por você |
| Verde | `#5FE0B0` | Conectado, concluído ou linha adicionada |

O nome usa a fonte Nunito, e a interface usa Inter.

## Como rodar

Precisa do Git, do Go 1.27 e do Node.js 26, ou mais novos.

```bash
git clone https://github.com/davimatosms/cubetrail.git
cd cubetrail
(cd web && npm install && npm run build)
go build -o bin/ade ./cmd/ade
./bin/ade
```

O programa mostra um endereço com a senha da sessão: abra-o no navegador. O binário já inclui a interface e fica com cerca de 21 MB de memória em repouso.

Para trabalhar só na interface, deixe o servidor aberto com `./bin/ade -dev-origin http://localhost:5173` e use `npm run dev` em `web/`. `npm run check` roda lint, testes e build.

### Celular

Converse e aprove pelo celular, de qualquer lugar, com o computador ligado e o CubeTrail aberto. Não é preciso instalar nada no celular.

1. Em Settings, na seção **Phone**, informe o endereço do servidor de passagem e escolha **Connect**.
2. Escolha **Show QR code** e aponte a câmera do celular para o código.
3. No celular, toque em **Pair**.

O celular lê as conversas, manda mensagens e responde aos pedidos, um de cada vez. Regras permanentes, configurações, agentes e apps ficam no computador. O CubeTrail continua fechado em `127.0.0.1`: é ele que liga para o servidor de passagem.

**O que o servidor de passagem vê.** As conversas passam cifradas, com uma chave que vai só no QR code. O servidor vê os endereços IP, os horários e o tamanho das mensagens. A página do celular também vem dele, então quem o controla poderia trocar a página e obter a chave: use um servidor seu ou de quem você confia.

Para ter o seu, compile a interface e rode o programa atrás de um proxy com HTTPS, que mantenha o cabeçalho `Host` e aceite WebSocket:

```sh
(cd web && npm ci && npm run build)
go build -o bin/relay ./cmd/relay
./bin/relay -addr 127.0.0.1:4830
```

Em `infra/relay/` há um serviço do systemd e um site do Nginx prontos para adaptar. Ele não guarda nada em disco. Para testar sem HTTPS, use `http://127.0.0.1:4830` no próprio computador.

**Com o Tailscale.** Quem já usa o [Tailscale](https://tailscale.com) pode dispensar o servidor de passagem: ligue **Use Tailscale instead**, escolha **Pair a phone** e digite o código no celular. Os celulares usam a porta seguinte à do programa, 4824. Nunca use o Tailscale Funnel com ela: ele é público.

### Hooks

Um hook é um programa seu que roda antes ou depois de cada ação dos agentes. Crie em Settings ou, para um projeto, em `.cubetrail/hooks.json`:

```json
{"hooks": [{"moment": "before", "tool": "shell_exec", "command": "./scripts/confere.sh"}]}
```

O programa recebe um JSON na entrada padrão, com `moment`, `agent`, `tool`, `title`, `arguments`, `dir` e, depois da ação, `outcome`. Antes da ação, qualquer código de saída diferente de zero a bloqueia. Depois, o agente recebe a mensagem de erro. O limite é de um minuto.

Os seus hooks começam na sua pasta pessoal e têm o seu acesso: use o caminho completo e guarde o programa fora do projeto, onde um agente não o altera. Os do projeto só rodam depois que você confia no conteúdo do arquivo, e ficam presos à pasta como os comandos dos agentes. Se o arquivo mudar, nenhuma ação roda até você revisar.

### Instalador do Mac

`desktop/macos/build.sh 0.1.0` gera `site/public/download/CubeTrail.dmg`. Sem a assinatura da Apple, o Mac avisa na primeira abertura. Para tirar o aviso, é preciso ter a inscrição no Apple Developer Program e rodar com o nome do certificado em `SIGN_IDENTITY` e o perfil do `notarytool` em `NOTARY_PROFILE`.

O app instalado consulta as versões publicadas no GitHub uma vez por dia e avisa quando há uma mais nova.

## Organização

```text
ARCHITECTURE.md   Decisões técnicas, banco de dados, eventos e fases
docs/API.md       Rotas, comandos e eventos do servidor
cmd/ade/          Entrada do servidor em Go
internal/         Módulos do servidor
web/              Interface (Vite, React, TypeScript e Tailwind)
site/             Landing page estática
CONTRIBUTING.md   Convenções de código e de commits
design/marca/     Logo e ícone oficiais
design/telas/     Telas em SVG e PNG, com os scripts que as geram
design/CubeTrail.figcraft   Arquivo editável do design
```

## Créditos

Ícones da interface: [Lucide](https://lucide.dev) (ISC). Ícones dos apps: [Simple Icons](https://simpleicons.org) (CC0). As marcas citadas pertencem aos seus donos, e o CubeTrail não tem vínculo com elas.

## Licença

[MIT](LICENSE)
