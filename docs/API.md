# API do servidor

O servidor atende só em `127.0.0.1`, na porta 4823 por padrão. A interface usa REST para ler e configurar, e WebSocket para conversar.

Um teste confere se todas as rotas, eventos e comandos do código aparecem aqui.

## Acesso

Ao iniciar, o programa mostra um endereço `/auth?token=…`. Abri-lo grava o cookie da sessão. Fora do navegador, envie `Authorization: Bearer <token>`. O token muda a cada início. Só `GET /api/health` responde sem ele.

| Opção | Variável | Para quê |
|---|---|---|
| `-port` | `CUBETRAIL_PORT` | Porta. `0` escolhe uma livre |
| `-data-dir` | `CUBETRAIL_DATA_DIR` | Pasta dos dados |
| `-stop-with-input` | | Encerra quando a entrada padrão fecha. O app do Mac usa para não deixar o servidor aberto se cair |
| `-dev-origin` | | Origem extra em desenvolvimento, como `http://localhost:5173` |
| `-log-level` | | `debug`, `info`, `warn` ou `error` |
| | `CUBETRAIL_OLLAMA_URL` | Endereço do Ollama, se não for o padrão |

## Convenções

- Corpos em JSON, com `Content-Type: application/json`. Campo desconhecido é recusado.
- Datas em RFC 3339.
- `PATCH` muda só os campos enviados.
- Erros: `{"error": {"code": "…", "message": "…", "field": "…"}}`. `message` pode ser mostrada ao usuário, e `field` só vem quando um campo é inválido.

| Status | Códigos |
|---|---|
| 400 | `invalid_request`, `invalid_field` |
| 401 e 403 | `unauthenticated`, `forbidden_host`, `forbidden_origin`. No celular, também `unpaired`, `wrong_code` e `computer_only` |
| 502 | `tailscale`: o Tailscale não respondeu, com o motivo em `message` |
| 404 | `not_found`, `interface_not_built` |
| 409 | `conflict`, `nothing_to_export`, `file_exists`, `no_project`, `unsaved_work`, `login_in_progress`, `claude_code_unavailable`, `chatgpt_unavailable`, `onboarding_incomplete`, `update_unavailable`, `not_original` |
| 413 e 415 | `too_large`, `unsupported_media_type` |
| 500 | `internal`. O detalhe fica só no log |
| 502 e 503 | `app_unavailable`, `community_unavailable`, `ollama_unavailable` |

## Primeiro uso

| Rota | O que faz |
|---|---|
| `GET /api/onboarding` | `done`, `project`, `ready_providers` e `missing`, com `project`, `ai` ou `model` |
| `POST /api/onboarding/project` | Confere `{dir}` sem escolher a pasta: `valid`, `reason`, `git`, `branch` e `rules_files`, os `AGENTS.md` e `CLAUDE.md` que os agentes seguem |
| `POST /api/onboarding/choose-folder` | Abre o seletor de pastas do sistema e responde como a rota acima. `dir` vem vazio se a pessoa desistir |
| `POST /api/onboarding/complete` | Cria a equipe de `{templates}`, com os ids dos modelos, e conclui. Responde as configurações e `agent_ids`, na ordem dos modelos. Um agente que já existe não é criado de novo. Se falta algo, responde `onboarding_incomplete` e não cria ninguém |

## Agentes

Campos: `name`, `role`, `provider` e `model` (vazios usam o modelo padrão), `workspace_mode` (`none`, `shared` ou `worktree`), `max_steps`, `color` (`violet`, `blue`, `teal`, `pink`, `lime`, `red`, `ice`, `classic`, `orange`, `gold`, `mint` ou `blush`), `accessory` (`none`, `beret`, `headphones`, `glasses`, `hardhat` ou `gradcap`), `permissions`, que associa `read_files`, `write_files` e `run_commands` a `allow` ou `ask`, e `full_access` (`false` por padrão), que dispensa as perguntas, menos as que sempre são feitas.

`look` é opcional e traz uma peça para cada parte: `head`, `face`, `neck`, `outfit` e `hand`, mais `tints`, com a cor de uma peça em `#rrggbb`. Os nomes aceitos estão em `internal/domain/look.go`. Com `look`, o `accessory` é ignorado no desenho. Sem ele, a resposta traz `null` e vale o `accessory`.

| Rota | O que faz |
|---|---|
| `GET /api/agents` | Lista |
| `GET /api/agents/templates` | Modelos para criar um agente: `id`, `name`, `role`, `group`, `color`, `accessory` e `instructions` |
| `POST /api/agents` | Cria |
| `GET /api/agents/{id}` | Um agente |
| `GET /api/agents/{id}/export` | Arquivo com aparência, instruções e skills da pessoa que o agente usa. Sem memória, permissões, apps nem modelo |
| `PATCH /api/agents/{id}/listing` | Organiza a lista: `{pinned, hidden, unread}`, só o que mudou. Um agente oculto continua trabalhando |
| `POST /api/agents/{id}/duplicate` | Copia instruções, permissões, regras, apps e skills. Memória, conversas e a permissão total não vão |
| `POST /api/agents/import` | Cria um agente a partir desse arquivo, com as permissões de um agente novo. Skills que a pessoa já tem não mudam |
| `GET /api/agents/{id}/share` | O que iria para a comunidade: `agent` (o mesmo do arquivo), `has_secret` e `submission`, com `url` do GitHub e, se não couber nela, `text` para colar. Não envia nada |
| `GET /api/community/agents` | Agentes aprovados, lidos de `community/agents.json` no GitHub: o arquivo do agente, `id` e `author`. Os que esta versão não entende ficam de fora |
| `PATCH /api/agents/{id}` | Edita |
| `DELETE /api/agents/{id}` | Apaga o agente e suas conversas. Ver "Trabalho não salvo" |
| `GET /api/agents/{id}/soul` e `PUT /api/agents/{id}/soul` | Instruções, em `{content}` |
| `GET /api/agents/{id}/memory` e `PUT /api/agents/{id}/memory` | Memória, em `{content}`. As linhas `## ` separam os temas |
| `GET /api/memory` e `PUT /api/memory` | Memória comum a todos os agentes, em `{content}` |

## Conversas

| Rota | O que faz |
|---|---|
| `GET /api/threads` | Lista, a mais recente primeiro. `busy` diz se há agentes trabalhando, e `preview` e `preview_role` trazem o começo da última mensagem. `task_from` é o agente que passou o último trabalho, vazio quando foi a pessoa. `failed` diz que o último trabalho terminou em erro |
| `POST /api/threads` | Cria com `{agent_id, title}`. Com `plan_mode: true`, já começa no modo plano |
| `GET /api/threads/{id}` | Uma conversa |
| `PATCH /api/threads/{id}` | Muda só o que for enviado: `title` e `plan_mode`. No modo plano, os agentes só leem até a pessoa aprovar um plano |
| `DELETE /api/threads/{id}/todos` | Dispensa os passos que ficaram na tela. Só com a conversa parada. Eles voltam se o agente enviar a lista de novo |
| `DELETE /api/threads/{id}` | Apaga. Ver "Trabalho não salvo" |
| `GET /api/threads/{id}/messages` | `messages` e `has_more`. Para a página anterior, envie `before` com a menor `position` recebida. `limit` vai até 200 |
| `POST /api/threads/{id}/attachments` | Envia um arquivo de até 10 MB: o conteúdo no corpo e o nome, codificado como URL, em `X-File-Name`. Aceita PNG, JPEG, GIF, WebP, PDF e texto. Sem mensagem, é apagado depois de um dia |
| `POST /api/threads/{id}/handoff` | Escreve o contexto para outro app, com uma chamada ao modelo: `content` e `hidden_keys`, quantas possíveis chaves foram escondidas. Usa só o que a pessoa e os agentes escreveram, sem o resumo automático nem os resultados das ferramentas. Se a conversa não couber, ficam as mensagens mais novas. Não grava nada. Fechar a conexão interrompe. Sem mensagens, `nothing_to_export` |
| `PUT /api/project/handoff` | Grava `{thread_id, content, replace}` em `HANDOFF.md`, na raiz do projeto da conversa, com até 1 MB. Se o arquivo existe, só com `replace: true`; senão, `file_exists`. Sem projeto, `no_project` |
| `POST /api/handoff/read` | Recebe um arquivo de texto no corpo, com até 40.000 caracteres, e devolve `content` e `hidden_keys`. Não grava nada. Vazio, longo demais ou que não é texto responde `invalid_field` |
| `GET /api/search?q=` | `messages`: as 20 mais recentes com todas as palavras, com `thread_id`, `position`, `role`, `created_at` e `snippet`, em partes `{text, is_match}` |
| `GET /api/attachments/{id}` | O arquivo |
| `GET /api/files` | Arquivos feitos pelos agentes, do mais novo ao mais antigo. `agent_id` filtra. Envie `next_before` em `before` para continuar; zero é o fim |
| `GET /api/pages` | Relatórios que os agentes mantêm, com o texto em `content`. `thread_id` fica vazio quando a conversa foi apagada |
| `DELETE /api/pages/{id}` | Apaga a página |
| `GET /api/agents/{id}/vision` | `model`, `images` e `pdfs`: o que o modelo do agente consegue abrir |
| `POST /api/threads/{id}/rewind` | Volta para antes de `{message_id}`, uma mensagem da pessoa: ela e as seguintes são apagadas. Os arquivos do projeto não mudam |
| `GET /api/threads/{id}/changes` | `answers`: respostas que mudaram arquivos pelas ferramentas de edição. `message_id` é a mensagem que a resposta atende, `files` o total, e `restored` e `kept` o que aconteceu ao desfazer |
| `GET /api/threads/{id}/changes/{message}` | `files`, com `path` e `effect`: o que aconteceria agora ao desfazer. `restore`, `delete` ou `recreate`; `changed` e `no_copy` ficam como estão. Já desfeito responde `not_found` |
| `POST /api/threads/{id}/changes/{message}/undo` | Desfaz e responde como a lista. Só com a conversa parada. Se nenhum arquivo pode voltar, responde `conflict` |
| `POST /api/threads/{id}/branch` | Cria outra conversa com o que veio antes de `{message_id}` |
| `GET /api/threads/{id}/subtasks` | `subtasks`: partes do trabalho em andamento |
| `GET /api/threads/{id}/background` | `commands`: comandos em segundo plano, do mais antigo ao mais novo. `running` diz se ainda roda; `exit_code` é -1 quando foi parado |
| `GET /api/threads/{id}/background/{command}/output` | `output`: o começo e o fim do que o comando escreveu |
| `POST /api/threads/{id}/background/{command}/stop` | Para o comando e os processos que ele abriu |
| `GET /api/threads/{id}/browser` | `url`: o que a conversa tem aberto no navegador dos agentes, ou vazio |
| `POST /api/threads/{id}/browser/show` | Traz a janela para a frente |
| `DELETE /api/threads/{id}/browser` | Fecha a aba da conversa |
| `GET /api/threads/{id}/queue` | `messages`: o que a pessoa escreveu e nenhum agente leu ainda, na ordem de entrega. `steer` diz que entra no trabalho em andamento |
| `PATCH /api/threads/{id}/queue/{message}` | Muda o texto: `{content}` |
| `DELETE /api/threads/{id}/queue/{message}` | Tira da fila |
| `POST /api/threads/{id}/queue/{message}/send` | Envia já. Com um agente trabalhando, ele lê ao fim do passo atual |
| `GET /api/worktrees` | Cópias isoladas do projeto, com `branch`, `path` e `unsaved_work` |
| `DELETE /api/threads/{id}/worktree` | Remove a cópia e mantém a branch |

**Trabalho não salvo:** apagar agente, conversa ou cópia com mudanças fora de um commit responde `unsaved_work`. Para descartar, repita com `?discard_work=true`.

Uma mensagem tem `id`, `position`, `thread_id`, `role` (`user`, `agent`, `tool` ou `event`), `agent_id`, `content`, `tool_calls`, `tool_call_id`, `status` (`complete`, `stopped` ou `failed`), `provider`, `model`, `tokens_in`, `tokens_out`, `cached_tokens` e `created_at`. Em uma resposta, `model` é a versão exata que respondeu, quando o provedor informa.

## Aprovações

| Rota | O que faz |
|---|---|
| `GET /api/approvals` | As que esperam resposta. `concern` diz por que o revisor automático deixou a decisão para a pessoa |
| `GET /api/threads/{id}/approvals` | Todas de uma conversa |
| `POST /api/approvals/{id}/decision` | Responde com `{decision}`: `approved` ou `rejected`. Com `always: true`, a aprovação também vira regra. `comment` responde à pergunta do agente (`ask_user`) ou, na recusa, diz o que fazer. `edits: {campo: texto}` troca textos dos dados enviados a um app antes de aprovar; `details` volta com o que foi enviado |
| `GET /api/permission-rules` | `rules`, com `id`, `agent_id` (vazio: todos), `kind` (vazio: comando ou ação de app, `site` ou `search`), `app` (vazio quando não é de app), `pattern` e `effect` (`allow` ou `deny`) |
| `POST /api/permission-rules` | Cria uma regra: `{agent_id, kind, pattern, effect}`. Com `kind` vazio é de comando, e `*` vale por qualquer texto. Com `site`, o padrão é `docs.example.com` ou `*.example.com` |
| `DELETE /api/permission-rules/{id}` | Remove a regra |
| `GET /api/hooks` | `hooks` da pessoa (`id`, `moment`, `tool`, `command`) e `project`, com `file`, `status` (`none`, `untrusted`, `trusted` ou `changed`), `digest`, `error` e `hooks` |
| `POST /api/hooks` | Cria um hook: `{moment, tool, command}`. `moment` é `before` ou `after`, e `*` em `tool` vale por qualquer texto |
| `DELETE /api/hooks/{id}` | Remove o hook |
| `PUT /api/project-hooks/trust` | Confia nos hooks do projeto que a pessoa viu: `{digest}`. Recusa se o arquivo mudou |
| `DELETE /api/project-hooks/trust` | Deixa de confiar |
| `GET /api/skills` | `skills`, com `name`, `description`, `steps`, `origin` (vazio: da pessoa; senão, a pasta do projeto) e `agent_ids` (quem pode usar) |
| `POST /api/skills` | Cria uma skill da pessoa: `{name, description, steps}`. Começa ligada para todos os agentes |
| `PUT /api/skills/{name}` | Troca `{description, steps}` de uma skill da pessoa |
| `DELETE /api/skills/{name}` | Apaga a pasta de uma skill da pessoa |
| `PUT /api/skills/{name}/agents` | Define quem pode usar: `{agent_ids}`. Vale também para as do projeto |

Uma aprovação tem `id`, `thread_id`, `agent_id`, `tool_call_id`, `tool_name`, `title`, `details`, `status` (`pending`, `approved`, `rejected` ou `expired`), `created_at` e `can_always_allow`. `details` depende da ferramenta: por exemplo, `path` e `diff` para arquivos, `command` e `dir` para comandos, `app`, `tool` e `arguments` para apps, `skill` com `name`, `description` e `steps` para o rascunho que o agente quer salvar (`skill_save`), `schedule` com `id`, `title`, `prompt`, `cron` e `timezone` para a tarefa que ele quer agendar (`schedule_create`).

## Inteligência artificial

| Rota | O que faz |
|---|---|
| `GET /api/claude-code` | `installed`, `signed_in` e `plan` |
| `GET /api/claude-code/models` | Modelos: `[{name, label, versions}]`. `name` é o tipo, que usa sempre a versão mais nova. `versions` são as versões exatas, `[{name, label}]`, da mais nova para a mais antiga |
| `GET /api/claude-code/usage` | Uso do plano na última resposta: `five_hours` e `week` (`used_percent`, `resets_at`) e `updated_at`. Falta o que ainda não se sabe ou já zerou |
| `POST /api/claude-code/login` | Abre o login oficial |
| `POST /api/claude-code/install` | Abre a página de instalação |
| `GET /api/chatgpt` | `signed_in`, `plan_allowed`, `email`, `signing_in`, `login_error` e `usage_page` |
| `GET /api/chatgpt/models` | Modelos do plano |
| `POST /api/chatgpt/login` | Abre o login. `{other_account: true}` troca de conta |
| `POST /api/chatgpt/login/cancel` | Desiste do login |
| `POST /api/chatgpt/logout` | Sai. `revoked` diz se a OpenAI confirmou |
| `GET /api/ollama` | `state` (`not_installed`, `stopped` ou `ready`) e `version` |
| `POST /api/ollama/install` | Abre a página de instalação |
| `GET /api/ollama/models` | Modelos instalados |
| `POST /api/ollama/models/delete` | Apaga `{model}` |
| `GET /api/ollama/downloads` | Downloads em andamento |
| `POST /api/ollama/downloads` | Baixa `{model}`. O progresso chega por `ollama.download` |
| `POST /api/ollama/downloads/cancel` | Cancela `{model}` |
| `GET /api/providers` | Provedores por chave: `connected` e `key_hint` |
| `PUT /api/providers/{id}/key` | Confere e guarda `{key}` no cofre do sistema |
| `DELETE /api/providers/{id}/key` | Esquece a chave |
| `GET /api/providers/{id}/models` | Modelos do provedor |

## Apps

| Rota | O que faz |
|---|---|
| `GET /api/connections/catalog` | Apps conhecidos, com `url`, `access` (`login`, `code`, `own_client`, `token` ou `none`), `note`, `docs`, `steps` (o preparo antes de conectar, com `text` e `url`) e `content_url` (onde a pessoa escolhe o que o CubeTrail pode abrir) |
| `GET /api/connections` | Conectados, com `tools` e `agent_ids` |
| `POST /api/connections` | Conecta com token ou sem login: `{name, url, token, trusts_read_only}` |
| `POST /api/connections/local` | Conecta um servidor MCP que roda neste computador: `{name, command, variables, trusts_read_only, confirmed}`. O comando roda com o acesso da pessoa, sem isolamento, por isso `confirmed` precisa ser `true`. `variables` tem uma `NOME=valor` por linha e fica no cofre |
| `POST /api/connections/login` | Conecta pelo navegador: `{name, url, trusts_read_only, client_id, client_secret}` |
| `GET /api/connections/login` | `in_progress`, `error` e, ao terminar, `connection_id`. Enquanto a pessoa precisa colar um código no site do app, `name` e `code`, com `text` e `url` |
| `POST /api/connections/login/cancel` | Desiste do login |
| `POST /api/connections/{id}/login` | Entra de novo em um app conectado |
| `POST /api/connections/{id}/refresh` | Lê de novo as ferramentas |
| `PUT /api/connections/{id}/agents` | Troca a lista de quem pode usar: `{agent_ids}` |
| `PUT /api/connections/{id}/trust` | Decide se ler dispensa aprovação: `{trusts_read_only}`. Vale a partir do próximo turno |
| `DELETE /api/connections/{id}` | Desconecta. `revoked` diz se o app confirmou |

Um app recém-conectado não é visto por nenhum agente. Com `trusts_read_only`, as ferramentas que o app declara como somente leitura rodam sem aprovação. As outras sempre pedem.

## Tarefas agendadas

Campos: `title`, `prompt`, `cron` (cinco campos), `timezone` (como `America/Sao_Paulo`) e `enabled`.

| Rota | O que faz |
|---|---|
| `GET /api/schedules` | Lista, com `next_run_at` e `last_run` |
| `POST /api/schedules` | Cria, com `agent_id`. As respostas vão para uma conversa nova. `trigger` é opcional: `{kind: "project"}` ou `{kind: "app", connection_id, tool, arguments}`. Com ele, o `cron` diz quando conferir, e a tarefa só começa se algo mudou, até 3 vezes por hora. Em apps, só vale ferramenta de leitura que o agente usa sem perguntar. `trigger_error` diz por que a última conferência falhou. `suggest_tokens` maior que zero cria o agente principal: só lê, sugere e gasta até esse limite por vez. Só existe um, e o segundo responde 409 |
| `GET /api/schedules/{id}` | Uma tarefa |
| `PUT /api/schedules/{id}` | Substitui todos os campos. `enabled: false` pausa. Uma tarefa comum não vira agente principal, nem o contrário |
| `DELETE /api/schedules/{id}` | Apaga a tarefa e mantém a conversa |
| `POST /api/schedules/{id}/run` | Testa agora, até pausada, sem mudar o próximo horário. Responde 409 se já estiver rodando |
| `GET /api/schedules/{id}/runs` | Últimas 50 execuções |

Estados de uma execução: `running`, `waiting_approval`, `done`, `failed` e `interrupted`.

## Atividade e consumo

`since`, `until` (não incluído) e `agent_id` são filtros opcionais.

| Rota | O que faz |
|---|---|
| `GET /api/activity` | Histórico com `kind` (`answer`, `event`, `approval` ou `schedule`). Envie `next_cursor` em `cursor` para continuar |
| `GET /api/usage` | `total`, `agents`, `models` e `origins`, com `local`, `plan` e `key`. `cached_tokens` faz parte de `tokens_in` |
| `GET /api/actions` | Registro do que os agentes fizeram, do mais novo ao mais antigo, por 90 dias. `q` pesquisa, `agent_id` filtra, e `next_before` vai em `before` para continuar. `decision`: `automatic`, `permission`, `full_access`, `rule`, `user`, `reviewer`, `hook`, `mode` ou `expired`. `outcome`: `done`, `failed`, `interrupted` ou `not_run`. Sem os dados enviados nem os resultados, e com os segredos trocados por `[hidden]` |
| `GET /api/actions/export` | O mesmo registro em CSV, com os mesmos filtros |

## Configurações

| Rota | O que faz |
|---|---|
| `GET /api/version` | Versão instalada e, em `newer`, a mais nova, com `version`, `url` e `can_install` (esta cópia consegue se trocar pela nova). `update` diz em que ponto está a atualização: `stage` (vazio, `downloading`, `ready`, `waiting`, `restarting` ou `failed`), `done` e `total`, em bytes. Consulta o `version.json` do site no máximo uma vez por dia, ou 30 minutos depois de uma falha, sem enviar dados da pessoa. Compilado do código, `version` vem vazio e nada é consultado |
| `POST /api/version/download` | Baixa e confere a versão nova. Não faz nada se já começou. Responde 409 se esta cópia não se atualiza ou se a versão não está assinada |
| `POST /api/version/install` | `{now}`. Fecha o CubeTrail, troca o app e abre de novo. Com `now: false`, espera nenhum agente estar trabalhando. Não faz nada quando a troca já começou. Responde 409 sem uma versão baixada |
| `/api/phone…`, `/api/phones/{id}` e `/api/pair` | Adormecidas: respondem 404 no programa. Ver `infra/relay/README.md` |
| `GET /api/phone` | `phones` pareados, com `connected`; `relay`, com `address` e `connected`; e `host`, o endereço no Tailscale. `address` ou `host` vazio é aquele caminho desligado |
| `PUT /api/phone/relay` | Servidor de passagem dos celulares: `{address}`, com `https://`. Vazio desliga |
| `POST /api/phone/qr` | QR code de pareamento, com `rows` (linhas de `0` e `1`) e `expires_at`. Vale uma vez, por 5 minutos. O endereço dele leva a chave do celular depois do `#`, que o navegador não envia ao servidor |
| `PUT /api/phone` | Liga ou desliga: `{enabled}`. Ligar pede ao Tailscale para oferecer a porta dos celulares só aos aparelhos da pessoa |
| `POST /api/phone/code` | Código de pareamento, com `url` e `expires_at`. Vale uma vez, por 5 minutos e até 5 tentativas |
| `DELETE /api/phones/{id}` | Tira o acesso do celular e encerra o que ele tem aberto |
| `POST /api/pair` | Só na porta dos celulares: `{code, name}`. Pelo QR code, só `{name}`, dentro do canal cifrado |
| `GET /api/projects` | `projects`: `id`, `current`, `dir`, `valid`, `reason`, `git`, `branch` e `rules_files`. Pasta sumida vem com `valid: false` |
| `POST /api/projects/{id}/select` | Mostra este projeto. As conversas dos outros continuam trabalhando |
| `PUT /api/projects/{id}` | Aponta o novo lugar da pasta: `{dir}`. `conflict` se um agente trabalha nele |
| `DELETE /api/projects/{id}` | Tira da lista e pausa os agendamentos. Não apaga arquivos, conversas nem regras: voltam com a mesma pasta. Recusa o último e `conflict` se um agente trabalha nele |
| `GET /api/settings` | Lê |
| `PATCH /api/settings` | Muda `project_dir` (pasta nova vira um projeto), `simple_model`, `complex_model` e `reviewer_model` (`{provider, model}`; vazio desliga o revisor automático), `max_steps`, `turn_token_budget`, `tool_output_limit`, `notifications` (`needs_approval`, `failure` e `schedule_done`), `animations`, `island` (os agentes em volta da câmera do Mac), `shortcut_on` e `shortcut` (o atalho global do Mac, como `Alt+Shift+Space`: dois ou mais de `Control`, `Alt`, `Shift` e `Meta` com `Space`, `KeyA` a `KeyZ` ou `Digit0` a `Digit9`) |
| `GET /api/health` | Diz se o servidor está no ar |

## WebSocket

`GET /api/ws`. Os dois lados enviam `{type, thread_id, payload}`. Se a conexão cair, reconecte e leia a conversa de novo: eventos perdidos não são repetidos.

### Comandos

| Tipo | `payload` |
|---|---|
| `user.message` | `{content, attachment_ids}`. `@coder` no texto chama outro agente. Com um agente trabalhando, a mensagem entra na fila, que anda sozinha quando ele termina bem |
| `approval.decision` | `{approval_id, decision, always, comment, edits}` |
| `thread.stop` | `{}` |

### Eventos

| Tipo | `payload` |
|---|---|
| `thread.status` | `busy`: os agentes da conversa começaram ou terminaram |
| `message.created` | Uma mensagem já salva, de qualquer `role`. `linked_thread_id` é a outra conversa de uma tarefa entre agentes: em `agent`, a mensagem é a tarefa e ele diz de onde veio; em `event`, onde ela é feita |
| `message.start` | `message_id`, `agent_id`, `agent_slug` |
| `message.delta` | `message_id`, `chunk` |
| `message.end` | `message_id`, `status`, `tokens_in`, `tokens_out`, `cached_tokens` |
| `thread.rewound` | A pessoa voltou a uma mensagem: as últimas foram apagadas |
| `subtasks.updated` | `subtasks`: partes do trabalho em andamento, com `id`, `title` e `status` (`running`, `done` ou `failed`). Vazio quando todas terminam |
| `plan_mode.changed` | `plan_mode`: se os agentes da conversa só podem ler |
| `todos.updated` | `todos`: todos os passos do trabalho, com `text` e `status` (`pending`, `in_progress` ou `done`) |
| `background.updated` | `commands`: todos os comandos em segundo plano da conversa |
| `browser.updated` | `url`: o endereço aberto no navegador dos agentes. Vazio quando a aba fecha |
| `queue.updated` | `messages`: a fila inteira da conversa |
| `tool.call` | `tool_call_id`, `agent_id`, `tool_name`, `args` |
| `tool.result` | `tool_call_id`, `status`, `preview` |
| `approval.required` | A aprovação |
| `approval.resolved` | A aprovação, com o novo `status` |
| `schedule.created` | Um agente agendou uma tarefa, depois da confirmação |
| `schedule.run` | `task_id`, `run_id`, `status`, `next_run_at` |
| `pages.updated` | Uma página foi salva ou apagada. Leia a lista de novo |
| `agents.updated` | Um agente foi criado, alterado ou apagado. Leia `/api/agents` de novo |
| `settings.updated` | Um ajuste mudou. Leia `/api/settings` de novo |
| `ollama.download` | `model`, `status`, `completed_bytes`, `total_bytes`, `error` |
| `agent.error` | `agent_id`, `reason` |
| `command.error` | `command`, `message`. Só para quem enviou o comando |
