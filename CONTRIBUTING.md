# Como contribuir

## Organização da interface

| Pasta em `web/src` | Responsabilidade | Pode depender de |
|---|---|---|
| `domain/` | Tipos e regras do produto, sem React | nada |
| `data/` | Dados de exemplo, até o backend existir | `domain` |
| `state/` | Estado da aplicação e as ações que o alteram | `domain` |
| `shared/` | Componentes e funções usados por várias telas | `domain` |
| `features/` | Uma pasta por tela | `domain`, `state`, `shared` |
| `layout/` | Estrutura comum e navegação | `domain`, `state`, `shared` |

Uma tela não importa arquivos de outra. O que as duas precisam vai para `shared/` ou `domain/`.

## Código

- Nomes em inglês que digam o que a função faz: `decideApproval`, e não `handleData`. Textos da interface em português.
- Regras do produto ficam em funções puras no `domain/` ou no reducer, com teste.
- Comentários explicam o motivo, não repetem o código.
- Toda mudança de estado passa por uma ação nomeada em `state/workspaceReducer.ts`.
- Laranja (`attention`) só aparece quando algo espera pelo usuário.

## Servidor em Go

- Cada pacote em `internal/` tem uma responsabilidade, descrita no comentário do pacote.
- Interfaces ficam em quem as usa, e só quando há mais de uma implementação ou para isolar um teste.
- Toda goroutine recebe `context.Context` e tem quem espere por ela terminar.
- Erros sobem com contexto (`fmt.Errorf("abrir banco: %w", err)`). Segredos nunca entram em erro, log ou evento.
- Antes do push: `gofmt -l cmd internal`, `go vet ./...` e `go test -race ./...`.

## Commits e revisão

- Formato [Conventional Commits](https://www.conventionalcommits.org/pt-br), em português: `feat(web): adiciona tela de plugins`.
- Cada OS do [quadro](https://github.com/users/davimatosms/projects/3) tem uma issue, e o commit a fecha com `Closes #N`.
- Um commit por mudança lógica. O corpo explica o porquê quando não for óbvio.
- `npm run check` precisa passar antes do push.
- Mudança de banco, evento ou regra de segurança atualiza o `ARCHITECTURE.md` no mesmo commit. Mudança de rota ou evento atualiza o `docs/API.md`.
