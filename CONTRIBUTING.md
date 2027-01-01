# Como contribuir

Antes de tudo, leia o [REGRAS.md](REGRAS.md): ele explica o processo, do plano ao Done.

## Organização da interface

| Pasta em `web/src` | Responsabilidade | Pode depender de |
|---|---|---|
| `domain/` | Tipos e regras do produto, sem React | nada |
| `api/` | Pedidos ao servidor, eventos ao vivo e cache | `domain` |
| `shared/` | Componentes e funções usados por várias telas | `domain`, `api` |
| `features/` | Uma pasta por tela, ou por assunto comum a mais de uma: `approvals/`, `project/` e `aiProviders/` | `domain`, `api`, `shared` |
| `layout/` | Estrutura comum e navegação | `domain`, `api`, `shared` |
| `test/` | Servidor falso e ajudantes de teste | tudo |

Uma tela não importa arquivos de outra. O que as duas precisam vai para uma pasta de assunto, `shared/` ou `domain/`.

## Código

- Nomes em inglês que digam o que a função faz: `decideApproval`, e não `handleData`. Textos da interface em inglês.
- Regras do produto ficam em funções puras no `domain/`, com teste.
- Comentários explicam o motivo, não repetem o código.
- O servidor é a fonte dos dados. A tela não guarda cópia: lê pelos hooks de `api/`, e os eventos ao vivo atualizam o cache em `api/liveEvents.ts`.
- Laranja (`attention`) só aparece quando algo espera pelo usuário.

## Servidor em Go

- Cada pacote em `internal/` tem uma responsabilidade, descrita no comentário do pacote.
- Interfaces ficam em quem as usa, e só quando há mais de uma implementação ou para isolar um teste.
- Toda goroutine recebe `context.Context` e tem quem espere por ela terminar.
- Erros sobem com contexto (`fmt.Errorf("abrir banco: %w", err)`). Segredos nunca entram em erro, log ou evento.
- Antes do push: `gofmt -l cmd internal`, `go vet ./...` e `go test -race ./...`.

## Commits e revisão

- Formato [Conventional Commits](https://www.conventionalcommits.org/pt-br), em português: `feat(web): adiciona tela de plugins`.
- Cada OS ou US do [quadro](https://github.com/users/davimatosms/projects/3) tem uma issue, e o commit a fecha com `Closes #N`.
- Um commit por mudança lógica. O corpo explica o porquê quando não for óbvio.
- `npm run check` precisa passar antes do push.
- O GitHub repete essas verificações no servidor, na interface e no site em cada push para a `main` ou para uma branch `v*/...`, e em cada pull request ([checks.yml](.github/workflows/checks.yml)). Só junte na `main` com as três verdes.
- Mudança de banco, evento ou regra de segurança atualiza o `ARCHITECTURE.md` no mesmo commit. Mudança de rota ou evento atualiza o `docs/API.md`.

## Trabalhar só na interface

Deixe o servidor aberto com `./bin/ade -dev-origin http://localhost:5173` e use `npm run dev` em `web/`. `npm run check` roda lint, testes e build.

## Instalador do Mac

`desktop/macos/build.sh 0.1.0` gera `site/public/download/CubeTrail.dmg`. Sem a assinatura da Apple, o Mac avisa na primeira abertura. Para tirar o aviso, é preciso ter a inscrição no Apple Developer Program e rodar com o nome do certificado em `SIGN_IDENTITY` e o perfil do `notarytool` em `NOTARY_PROFILE`.

Os botões do site baixam da última versão no GitHub, então crie essa versão com o mesmo `CubeTrail.dmg` antes de publicar o site. Ao publicar uma versão, gere o `version.json` assinado com `go run ./cmd/sign-release 0.1.0 site/public/download/CubeTrail.dmg > site/public/version.json`, troque o número em `site/index.html` e nos dois READMEs, e dê o número e a data a "Next version" no `CHANGELOG.md`. O app lê o `version.json` do site para avisar quem está em uma versão antiga, então ele só pode ir ao ar junto com o instalador.

A chave que assina fica nas Chaves do Mac de quem publica, no item "CubeTrail Release". Ela nunca entra no repositório. A parte pública está em `internal/updates/release.go`. Sem a chave, quem já tem o CubeTrail não recebe mais atualização pelo app e precisa instalar à mão uma versão com a chave nova.
