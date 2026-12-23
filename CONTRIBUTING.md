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

## Commits e revisão

- Formato [Conventional Commits](https://www.conventionalcommits.org/pt-br), em português: `feat(web): adiciona tela de plugins`.
- Um commit por mudança lógica. O corpo explica o porquê quando não for óbvio.
- `npm run check` precisa passar antes do push.
- Mudança de banco, evento ou regra de segurança atualiza o `ARCHITECTURE.md` no mesmo commit.
