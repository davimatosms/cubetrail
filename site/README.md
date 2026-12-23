# Site do CubeTrail

Landing page estática, sem framework e sem rastreadores. Segue o desenho em [`design/site/`](../design/site/).

```bash
npm install
npm run dev     # abre em modo de desenvolvimento
npm run check   # tipos, build e testes da página pronta
```

## Publicar

`npm run build` gera a pasta `dist/`, que funciona em qualquer hospedagem de arquivos, na raiz de um domínio ou dentro de uma pasta. O endereço público é usado no cartão que aparece ao compartilhar o link. O padrão é `https://davimatosms.github.io/cubetrail/`. Para outro, com barra no fim:

```bash
SITE_URL=https://exemplo.com/ npm run build
```

O site ainda não foi publicado.

## Imagens

- Mascotes, logo e ícones dos apps: `python3 design/site/exporta_imagens.py`, a partir do design.
- `tela.webp` e `tela-celular.webp`: capturas do programa. Refaça quando a tela de conversa mudar.
- `compartilhar.png`: cartão de 1200 x 630 para redes sociais.
