// Conversa sem os comandos do agente (V5-26): proposta desenhada sobre a tela do app, antes do código.
// Uso: node design/telas/do-app/gerar.mjs "" ../conversa-limpa/
import { fala, ferramenta, historia, mudanca, chama, troca } from "../do-app/dados.mjs";

const ROTA = "/agents/coder/conversations/t-coder";
const usa = (nome, argumentos) => ferramenta("t-coder", "coder", nome, argumentos, 4);
const diz = (texto) => fala("t-coder", "agent", texto, 4, { agent_id: "coder" });
const PEDIDO = fala("t-coder", "user", "The login test fails on Safari. Can you find out why?", 6);
const INICIO = [
  PEDIDO,
  diz("I'll read the test and the login screen first."),
  ...usa("fs_search", { query: "login" }),
  ...usa("fs_read", { path: "tests/login.spec.ts" }),
  ...usa("shell_exec", { command: "cd ~/shop && npx playwright test tests/login.spec.ts --project=webkit --reporter=line 2>&1 | tail -40" }),
  diz("The test clicks Sign in before Safari finishes loading the form. I'll confirm that."),
  ...usa("fs_read", { path: "src/login/LoginForm.tsx" }),
];
const RODANDO = fala("t-coder", "agent", "", 1, { agent_id: "coder", tool_calls: [{ id: "agora", name: "shell_exec", arguments: { command: "npx playwright test --project=webkit" } }] });
const FIM = [
  ...usa("shell_exec", { command: "npx playwright test tests/login.spec.ts --project=webkit --repeat-each=10" }),
  ...usa("git_diff", {}),
  diz("Found it. The button is on the page before the form can answer, and only Safari is slow enough to show it.\n\nThe test should wait until the button is enabled. It's one line in `tests/login.spec.ts`. Want me to change it?"),
];
const PRONTA = { "/approvals": { approvals: [] }, ...historia("t-coder", [...INICIO, ...FIM]) };
const TRABALHANDO = { "/approvals": { approvals: [] }, ...historia("t-coder", [...INICIO, RODANDO]), ...troca("/threads", "t-coder", { busy: true }) };
const ESPERANDO = { "/approvals": { approvals: [mudanca] }, ...historia("t-coder", [fala("t-coder", "user", "An agent must not loop forever. Limit it to 8 steps.", 6), diz("I'll read the main loop first."), ...usa("fs_read", { path: "internal/orchestrator/runner.go" }), ...usa("fs_read", { path: "internal/orchestrator/guard.go" }), chama("t-coder", mudanca, "The right place is guard.go, which runs before each call to the model.")]) };

/** Roda na página: tira as linhas de comando e põe a linha de passos, ou os três pontos. */
export const SCRIPT = `
  window.passos = ({ trabalhando = false, aberta = false, falhou = 0 }) => {
    const lista = document.querySelector('ol[role=log]');
    const linhas = [...lista.children].filter((li) => li.querySelector(':scope > .pl-4.text-ink-muted'));
    linhas.forEach((li) => li.remove());
    const novo = document.createElement("li");
    novo.className = "flex min-w-0 flex-col";
    if (trabalhando) {
      novo.innerHTML = '<div class="flex items-center gap-2 self-start rounded-panel bg-bubble px-4" style="height:42px">' + '<span class="size-2 rounded-full bg-ink"></span>'.repeat(3) + '</div>';
      return void lista.append(novo);
    }
    const seta = '<svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="' + (aberta ? "m6 9 6 6 6-6" : "m9 18 6-6-6-6") + '"/></svg>';
    novo.innerHTML = '<button type="button" class="flex items-center gap-1 self-start pl-4 text-detail text-ink-muted"><span>' + linhas.length + ' steps</span>' + (falhou ? '<span class="text-danger">· ' + falhou + ' failed</span>' : "") + seta + '</button>';
    if (aberta) {
      const caixa = document.createElement("div");
      caixa.style.cssText = "display:flex;flex-direction:column;gap:10px;margin-top:10px";
      linhas.forEach((li) => caixa.append(...li.children));
      novo.append(caixa);
    }
    const cartao = [...lista.children].find((li) => li.innerText.includes("Can I change"));
    for (const li of [...lista.children]) if (!li.innerText.trim() && !li.querySelector("img, svg, button")) li.remove();
    cartao ? cartao.before(novo) : lista.append(novo);
    const area = lista.parentElement;
    area.scrollTop = area.scrollHeight;
  };
`;

const mostra = (opcoes = {}) => ["monta", `() => passos(${JSON.stringify(opcoes)})`];
const ESTREITA = [480, 720]; // A menor janela que o app do Mac aceita.

export const CENAS = [
  ["limpa-1-trabalhando", ROTA, TRABALHANDO, [mostra({ trabalhando: true })]],
  ["limpa-2-pronta", ROTA, PRONTA, [mostra()]],
  ["limpa-3-aberta", ROTA, PRONTA, [mostra({ aberta: true })]],
  ["limpa-4-falhou", ROTA, PRONTA, [mostra({ falhou: 1 })]],
  ["limpa-5-aprovacao", ROTA, ESPERANDO, [mostra()]],
  ["limpa-6-estreita", ROTA, PRONTA, [mostra({ aberta: true })], ESTREITA],
];
