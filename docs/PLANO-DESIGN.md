# Plano de design: dar vida ao CubeTrail

Este plano parte das 23 telas atuais (`design/telas/do-app/real/`) e do código em `web/src`. Ele diz o que falta, as regras do novo design e os itens do backlog V3.

## 1. O que falta hoje

| O que se vê | Onde | Efeito |
|---|---|---|
| O pinguim é uma imagem parada, com a mesma cara pensando, trabalhando, esperando ou com erro | `shared/mascot/Mascot.tsx` | O personagem é enfeite, não informa nada |
| O estado do agente só aparece em texto ("Working…", "Needs you") | `ConversationHeader.tsx`, `AgentLink.tsx` | É preciso ler para saber o que acontece |
| A conversa nova é uma tela quase vazia | tela 01 | A pessoa não sabe o que pedir |
| A tarefa entregue a outro agente é uma linha cinza | tela 26 | O diferencial do produto, a equipe, passa despercebido |
| Mensagens, painéis e diálogos aparecem de repente | todas | O app parece seco |
| O site tem pinguins de corpo inteiro, neve e montanha, e o app não tem nada disso | site e app | Parecem dois produtos |

Hoje o app só anima os três pontos de "pensando", o ícone de carregamento, o destaque da busca e pequenas transições de botões e setas.

## 2. Regras do novo design

1. **Movimento informa.** Cada animação responde a algo real: um evento do servidor ou um gesto da pessoa. Nada finge trabalho que não existe.
2. **Um protagonista por vez.** Na tela, só um pinguim faz movimento grande. Os outros, no máximo, piscam.
3. **O texto continua.** O pinguim reforça o estado, mas nunca é a única forma de saber dele.
4. **A identidade fica.** Fundo preto. Laranja só para "esperando por você" e avisos. Azul para novidade.
5. **Dá para desligar.** O app respeita "Reduzir movimento" do Mac e tem um ajuste próprio.
6. **Leve.** O ícone e a interface usam SVG e CSS, e só `transform` e `opacity` se movem. O pinguim de corpo inteiro é 3D (`three`), carregado só nas telas que o mostram, a no máximo 30 quadros por segundo. Tudo para quando a janela está escondida ou a cena sai da tela. Sem placa de vídeo disponível, aparece uma imagem parada.
7. **Rápido.** Transições de interface duram de 120 a 240 ms e nunca atrasam um clique.

## 3. Os estados do pinguim

Quando dois estados valem ao mesmo tempo, vence o que está mais acima. A exceção é o erro: ele some quando o agente volta a trabalhar. Nas listas, o pinguim faz a pose do estado, mas só pisca.

| Estado | Quando | O que o pinguim faz |
|---|---|---|
| Esperando você | há aprovação ou pergunta pendente | olha para a pessoa e acena; ponto laranja |
| Erro | a última resposta falhou | olhos baixos, balança a cabeça uma vez |
| Trabalhando | uma ferramenta está em uso | olhos seguem a tarefa, corpo balança de leve |
| Pensando | esperando a resposta do modelo | olha para cima e para os lados |
| Terminou | a resposta acabou de chegar | pulinho e olhos felizes, uma vez |
| Parado | nada acontece | pisca de vez em quando |

## 4. Backlog V3

Cada item entrega algo que se vê no app e pode ser revisado sozinho.

### Onda 1: o pinguim vivo

| Item | O que é | Pronto quando | Depende de |
|---|---|---|---|
| V3-01 | Mockups e guia de movimento | FigCraft tem os seis estados em 38, 76 e 180 px, e as telas novas das ondas 2 e 3. O usuário aprovou | nenhum |
| V3-02 | Pinguim com estados | `Mascot` recebe o estado e anima olhos, cabeça e corpo, com as 7 cores e todos os acessórios. Sem estado, fica como hoje | V3-01 |
| V3-03 | Estados na conversa e na lista | O topo da conversa e a lista de agentes mostram o estado real, na prioridade da seção 3 | V3-02 |
| V3-04 | Reação por tipo de trabalho | Ler, escrever, rodar comando e navegar têm cada um um pequeno objeto junto ao pinguim da conversa | V3-03 |
| V3-05 | Ajuste de animações | Settings tem "Animations", com ligado e desligado. "Reduzir movimento" do Mac sempre vence | V3-02 |

### Onda 2: a conversa

| Item | O que é | Pronto quando | Depende de |
|---|---|---|---|
| V3-06 | Conversa nova com sugestões | A tela mostra o agente maior e três pedidos ligados à função dele. Clicar preenche o campo, sem enviar | V3-03 |
| V3-07 | Entrada de mensagens e painéis | Mensagens novas, painel lateral, menus e diálogos entram e saem com transição. O histórico abre sem animar | V3-01 |
| V3-08 | O momento da aprovação | O cartão ganha destaque ao chegar e responde à escolha. Aprovar e recusar funcionam pelo teclado | V3-03 |
| V3-09 | A entrega entre agentes | A linha cinza vira um cartão com os dois pinguins, a tarefa e o andamento, do envio à resposta | V3-03 |

### Onda 3: o mundo do CubeTrail

| Item | O que é | Pronto quando | Depende de |
|---|---|---|---|
| V3-10 | O acampamento | O topo de Activity mostra a equipe em 3D na neve, em volta da fogueira, cada um no seu estado. Clicar abre a conversa. Funciona com 1 e com 12 agentes | V3-03 |
| V3-11 | Primeiro uso | As quatro etapas têm o pinguim como guia, e o agente criado ganha uma chegada própria | V3-02 |
| V3-12 | Criar agente interativo | O pinguim segue o cursor e reage à troca de cor e de acessório | V3-02 |
| V3-13 | Telas vazias | Scheduled, Library, Plugins, Activity e a busca sem resultado têm uma cena própria e uma ação clara | V3-02 |
| V3-16 | A ilha em volta da câmera | No Mac, enquanto um agente trabalha, o rosto dele fica à esquerda da câmera e o que ele faz fica à direita, por cima de qualquer app. Abre com o mouse e quando o agente precisa da pessoa, sem tomar o teclado. Aprovar por ali segue as mesmas regras de segurança do app. Dá para desligar em Settings | V3-02 |

### Onda 4: acabamento

| Item | O que é | Pronto quando | Depende de |
|---|---|---|---|
| V3-14 | Base visual | Tamanhos de texto, espaços, cantos, sombras e estados de botão saem de uma escala única em `styles.css` | V3-01 |
| V3-15 | Revisão final | As telas do FigCraft foram geradas de novo a partir do app. Teclado, leitor de tela, contraste e consumo com 12 agentes foram conferidos | todos |

## 5. O que fica de fora

- **Sons:** cansam em uso diário. Podem voltar se alguém pedir.
- **Pontos, níveis e prêmios:** não ajudam a trabalhar.
- **Tela inicial:** o app continua abrindo direto nos agentes.

## 6. Regras para execução sem acompanhamento

1. Trabalhar na branch `v3/design`, um item por vez, na ordem das ondas. Nunca juntar na `main`.
2. **O V3-01 para e espera a aprovação do usuário.** Nenhum outro item começa antes.
3. Antes de marcar um item como pronto: `npm run check` em `web/` passa, a tela foi aberta e olhada com animação ligada e desligada, e a mudança foi revisada.
4. Um commit por item, em português, no padrão do repositório.
5. Não publicar o site, não gerar versão nova e não tocar nos dados do usuário em `~/Library/Application Support/CubeTrail`.
6. Não mudar o servidor em Go sem necessidade. Se um estado não puder ser descoberto com os eventos atuais, registrar isso no item antes de criar um evento novo.
7. Se um item falhar duas vezes pelo mesmo motivo, anotar no item e parar. Só seguir para outro que não dependa dele.
