# Cenas 3D das landing pages

`npm install` e depois `node faz.mjs <cena> <saida> final [argumento]` (macOS, com Google Chrome). A cena `letras` precisa da fonte `Nunito-Black.ttf` nesta pasta.

No Metal, o gelo sai preto sem esta correção em `node_modules/three-gpu-pathtracer/build/index.module.js`: em `iorRatioToF0`, troque o `pow` por `float q = ( 1.0 - eta ) / ( 1.0 + eta ); return q * q;`. Os demais `pow` que podem receber base negativa também foram limitados a zero.

## Página pronta no FigCraft

`c-serra.js` gera a montanha (`montanha`) e a neve da frente (`neve`) da abertura. Com o site aberto em `127.0.0.1:4173`, `../captura.mjs` lê a página e `../da_pagina.py` a transforma nos arquivos `v2-*.svg`, usados na página "10 · Landing Premium V2".
