# Estudo: para onde vão os tokens

Feito em 27/12/2026 (V5-09), depois de uma dúvida simples: o CubeTrail gasta demais?

## Como foi medido

1. **Uso real.** Somamos os tokens que o app já registra em cada chamada, em 308 chamadas de dois dias. Nenhum texto de conversa foi lido.
2. **Simulação.** Repetimos os tamanhos e os horários dessas conversas com outras regras, sem chamar modelo.
3. **Antes e depois.** O mesmo teste nas duas versões do programa, com o Claude Haiku, dados separados e uma conversa montada com arquivos deste repositório.

## O que encontramos

"Tokens novos" são os que não vieram do cache. Eles custam mais: um token lido do cache custa cerca de um décimo.

| Tipo de chamada | Chamadas | Tokens novos | Tokens escritos |
|---|---|---|---|
| Resumo automático da conversa | 10% | 41% | 46% |
| Primeira chamada de cada mensagem | 21% | 27% | 8% |
| Passos seguintes | 69% | 32% | 45% |

O maior desperdício era o resumo. Quando a conversa passa de 20.000 tokens, a parte antiga vira um resumo. Para isso, o modelo relia arquivos e saídas inteiros, sempre fora do cache, e escrevia sem limite de tamanho.

## O que mudou

- O resumo lê até 1.000 caracteres de cada resultado ou pedido de ferramenta, com o começo e o fim. O agente pode ler o arquivo de novo.
- Três ferramentas ficam fora desse corte: a pergunta a um colega, a pergunta à pessoa e as subtarefas (#134). O agente não consegue obter essas respostas de novo. O limite total de cada pedido de resumo continua igual.
- O resumo tem no máximo 400 palavras e deixa de fora o conteúdo de arquivos.
- As mensagens da pessoa e dos agentes continuam inteiras.

| Dois resumos seguidos, média de 2 testes | Antes | Depois | Diferença |
|---|---|---|---|
| Tokens de entrada, só arquivos | 68.439 | 12.889 | 81% menos |
| Tokens escritos, só arquivos | 6.219 | 3.917 | 37% menos |
| Tokens de entrada, com respostas de colegas | 68.348 | 31.888 | 53% menos |
| Tokens escritos, com respostas de colegas | 6.510 | 4.678 | 28% menos |

Medido em 28/12/2026, com o Claude Haiku e a versão 0.1.12. No segundo caso, 4 dos 16 resultados são respostas longas de um colega, que o resumo lê inteiras. No fim, a versão nova lembrou 6 de 6 fatos nos 4 testes. A antiga lembrou 6 em dois testes e 5 nos outros dois.

A quantidade escrita varia muito de um teste para outro: de 3.395 a 5.771 tokens na versão nova. A primeira medição, em 27/12/2026, tinha dado 81% e 43%.

Na simulação, isso corta cerca de metade do custo relativo das conversas longas. É uma estimativa: ela faz mais resumos do que o app fez de verdade.

## O que não fizemos, e por quê

- **Aumentar o limite de 20.000 tokens.** Faria menos resumos, mas na simulação gastaria mais. O cache expira entre uma mensagem e outra, e o histórico maior volta inteiro como token novo.
- **Resumir com um modelo mais leve ou com menos esforço.** Não reduziu os tokens no teste. Trocar de modelo também mudaria a escolha da pessoa.

## Limites

São só 2 testes por caso. Quanto mais respostas longas de colegas, da pessoa ou de subtarefas a conversa tem, menor é a economia.

São poucos testes, em um só modelo e com uma conversa montada. O uso real de uma pessoa não representa todas.

## Próximos alvos

1. A primeira chamada de cada mensagem, que perde parte do cache.
2. Os resultados de ferramentas, que são a maior parte do histórico.
