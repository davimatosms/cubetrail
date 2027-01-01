# Site do CubeTrail

Landing page estática e sem framework. O Web Analytics da Vercel conta as visitas, sem cookies de terceiros, e guarda a página, a origem, a localização aproximada e o sistema de quem visita. A página é em inglês. Segue a direção "Cume" de [`design/site/variacoes/`](../design/site/variacoes/).

```bash
npm install
npm run dev     # abre em modo de desenvolvimento
npm run check   # tipos, build e testes da página pronta
```

## Publicar

`npm run build` gera a pasta `dist/`, que funciona em qualquer hospedagem de arquivos, na raiz de um domínio ou dentro de uma pasta. O endereço público é usado no cartão que aparece ao compartilhar o link. O padrão é `https://cubetrail.vercel.app/`. Para outro, com barra no fim:

```bash
SITE_URL=https://exemplo.com/ npm run build
```

O site está em <https://cubetrail.vercel.app>, no projeto `cubetrail` da Vercel. A publicação é manual, porque o instalador não vai para o Git: gere-o antes, como descrito abaixo.

```bash
npm run check
npx vercel link --cwd dist --project cubetrail
npx vercel deploy --cwd dist --prod
```

A versão e o tamanho do instalador aparecem em dois lugares de `index.html`. Atualize-os junto com ele.

## Aplicativo para baixar

O instalador fica em dois lugares, e os dois precisam ser o mesmo arquivo:

- **Última versão no GitHub:** é o que os botões do site e os READMEs baixam. O GitHub conta cada download, sem coletar nada no site.
- **`public/download/CubeTrail.dmg`:** é de onde o app instalado se atualiza. Por isso as atualizações não entram na contagem. O arquivo não vai para o Git.

Crie a versão no GitHub **antes** de publicar o site. Sem isso, os botões entregam a versão anterior.

Para ver os downloads de cada versão:

```bash
gh api repos/davimatosms/cubetrail/releases --jq '.[] | "\(.tag_name) \([.assets[].download_count] | add)"'
```

Um download não prova que a pessoa instalou, e a mesma pessoa pode baixar mais de uma vez.

Gere o instalador em um Mac, antes do build do site:

```bash
../desktop/macos/build.sh 0.1.0
```

O aplicativo ainda não tem a assinatura da Apple, então o macOS bloqueia a primeira abertura, e a página explica como liberar. Quem tiver um Apple Developer ID pode assinar com `SIGN_IDENTITY` e depois notarizar a imagem.

## Imagens

- `mountain`, `snowfield`, `walk-*`, `standing-*` e retratos: cenas 3D de [`design/site/variacoes/cenas/`](../design/site/variacoes/cenas/), em WebP.
- `walk-*.webp`: 11 quadros de 360 px, na ordem descrita em `src/walkers.ts`.
- Visitantes: em uma de cada dez visitas, o Mestre da montanha (`master`), o do snowboard (`snowboarder`), o da sanfona (`accordionist`) ou o dos peixes (`fisher`) entra na fila. Para ver um deles: `?visitor=master`.
- `share.png`: a abertura da página em 1200 x 630, para redes sociais.
- `key-coin`: peça 3D de `c-peca.js`, na mesma pasta de cenas.
- `app-*.svg`: [Simple Icons](https://simpleicons.org) (CC0). `claude-code`, `codex` e `ollama`: [Lobe Icons](https://github.com/lobehub/lobe-icons) (MIT). As marcas são de seus donos e só identificam cada serviço.
- A esteira só mostra apps com servidor MCP oficial em que o CubeTrail consegue entrar (conferido em 23/12/2026).
