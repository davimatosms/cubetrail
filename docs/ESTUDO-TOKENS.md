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

## Segunda rodada: os dois alvos que sobraram (V5-14 e V5-15)

Feita em 29/12/2026, com 707 chamadas ao Claude e 102 resumos de quatro dias de uso real, de 25 a 28/12. Só tamanhos, horários e nomes de ferramentas foram lidos.

**O que perde o cache**

| Chamada | Parte dos tokens novos, sem contar os resumos |
|---|---|
| Passos normais, em que a conversa cresce | 62% |
| Primeira chamada depois de um resumo | 29% |
| Primeira chamada de uma mensagem, sem resumo antes | 4% |
| Depois de mais de 1 hora parado | 5% |

- No plano, o Claude Code guarda o cache por 1 hora. Em um teste real com o Haiku, a segunda mensagem leu do cache 10.295 dos 11.773 tokens.
- Entre uma mensagem e outra, os passos da resposta anterior voltam em outro formato e não aproveitam o cache.

**O que faz a conversa crescer**

- Cerca de 73% do crescimento entre passos são resultados de ferramentas, quase todos de comandos no terminal.
- A saída de comandos gasta 1 token a cada 2,2 caracteres, em média. O app estima 3.
- Os resultados já são cortados em 4.000 caracteres.

**O que simulamos**

O custo de hoje vale 100. Os pesos são: token novo 2, lido do cache 0,1 e escrito 5.

| Mudança | Cache de 1 hora | Cache de 5 minutos |
|---|---|---|
| Manter o mesmo formato entre mensagens (V5-14) | 98 | 99 |
| Encolher resultados antigos para 1.000 a 3.000 caracteres (V5-15) | 100 | 100 a 103 |
| Contar o token do cache como um décimo no limite por tarefa | 102 | 107 |

**Conclusão:** nenhuma das três compensa o código e o risco de o agente esquecer algo. Nada mudou no app. Encolher resultados adia o resumo, mas a conversa maior volta mais vezes, e um efeito anula o outro.

A simulação repete os tamanhos e os horários reais com outras regras. Ela não prevê mudanças no comportamento do agente e vale para o uso de uma pessoa.

## Aviso de comando em segundo plano (V5-19)

Medido em 29/12/2026 com o Claude Haiku: um comando de 75 segundos em segundo plano e uma pergunta sobre o resultado. Média de 2 testes por versão, com o cache já aquecido.

| | Consultando | Sendo chamado |
|---|---|---|
| Chamadas ao modelo | 4 | 3 |
| Tokens lidos | 26.144 | 19.581 |
| Lidos fora do cache | 912 | 1.439 |
| Tokens escritos | 340 | 378 |

São 25% menos tokens lidos, mas mais tokens fora do cache. Com os pesos da simulação acima, o custo fica 9% maior nesse caso. Consultar custa uma chamada a mais por minuto de espera, então a economia só deve aparecer em comandos mais longos, o que não foi medido. O ganho certo é outro: a conversa fica livre enquanto o comando roda.
