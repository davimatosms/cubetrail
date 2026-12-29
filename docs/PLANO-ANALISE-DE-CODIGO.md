# Plano: análise de código (V5-20)

Situação: **esperando a aprovação do dono**. Nenhum código do app foi escrito.

## O problema

Para achar onde uma função é definida ou usada, o agente busca texto e lê trechos de arquivos. No uso real de 25 a 28/12/2026, comandos que só buscam ou leem código foram cerca de 50% dos caracteres devolvidos por ferramentas. Outros 30% misturam isso com testes e Git.

## A ideia

Uma ferramenta, `code_find`, com o nome exato de um símbolo e o que procurar: a definição ou os usos. Quem responde é o programa de análise que o projeto da pessoa já tem.

## O que medimos

Protótipo descartável, em 29/12/2026, na interface do CubeTrail (TypeScript 6.0.3). Foram três perguntas sobre o código, com e sem a ferramenta. Todas as respostas passaram em uma conferência simples, que procura um nome esperado no texto.

| Modelo | Testes por versão | Tokens lidos | Custo estimado |
|---|---|---|---|
| Claude Haiku | 6 | 11.511 → 5.525 (52% menos) | 39% menor |
| Claude Sonnet | 3 | 9.913 → 8.609 (13% menos) | 17% menor |

O custo usa os pesos do [estudo de tokens](ESTUDO-TOKENS.md).

- O ganho veio de seguir um fluxo entre arquivos e de listar o que uma mudança afeta. Na pergunta simples, de quem usa uma função, o custo ficou de 7% a 9% **maior**.
- São poucos testes, com perguntas só de busca e instruções curtas. Em uma tarefa inteira, com edição e testes, o ganho será menor.
- A primeira resposta levou 3 segundos e as seguintes, poucos milissegundos. O programa usou 703 MB de memória.
- Ele respondeu dentro do isolamento de comandos do app.

## Escolhas propostas

| Escolha | Motivo |
|---|---|
| Começar por TypeScript e JavaScript | O programa de análise vem com o TypeScript do próprio projeto. O de Go (`gopls`) é instalado à parte |
| Usar o LSP, o protocolo padrão dos editores | O TypeScript 7 trocou o programa antigo, usado no protótipo, pelo LSP. O mesmo código poderá servir ao Go depois |
| Seguir a permissão de rodar comandos | O programa vem da pasta do projeto, então abri-lo é rodar código do projeto, mesmo que a pergunta só leia |
| Rodar no isolamento e fechar depois de alguns minutos parado | Segurança e memória |
| Só carregar a ferramenta em projeto com TypeScript 7 | Nos outros, a descrição dela gastaria tokens à toa |

**Limite:** projetos com TypeScript 6 ou anterior ficam de fora, inclusive a interface do CubeTrail hoje. O agente continua buscando como agora.

## Etapas

1. **Provar com o TypeScript 7.** Confirmar o comando do LSP, o isolamento e a memória, e repetir a medição. Sem ganho, o item para aqui.
2. **Ferramenta.** `code_find` com definição e usos, permissão, isolamento, aviso quando o programa falta e testes.
3. **Erros do código.** Mostrar os erros de um arquivo depois de uma edição, só se a medição mostrar vantagem sobre rodar o `tsc`.
4. **Conferência.** Medir no app com Claude e ChatGPT, e atualizar a documentação.

## Fica de fora

Go e outras linguagens, renomear símbolos, instalar programas pela pessoa e qualquer tela nova.
