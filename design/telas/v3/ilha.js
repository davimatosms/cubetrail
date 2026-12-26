// A ilha em volta da câmera do Mac. Medidas do recorte de um MacBook Air: 180 x 32 pontos.
const RECORTE = 180;
const formaDaIlha = (l, a, r) => `<svg width="${l + 16}" height="${a}" viewBox="0 0 ${l + 16} ${a}" style="position:absolute;left:-8px;top:0;display:block" aria-hidden="true"><path d="M0 0H${l + 16}Q${l + 8} 0 ${l + 8} 8V${a - r}Q${l + 8} ${a} ${l + 8 - r} ${a}H${8 + r}Q8 ${a} 8 ${a - r}V8Q8 0 0 0Z" fill="#000"/></svg>`;
const pontos = `<svg class="pontos" width="20" height="8" viewBox="0 0 20 8" aria-hidden="true"><circle cx="3" cy="4" r="2.5" fill="#fff"/><circle cx="10" cy="4" r="2.5" fill="#bbb"/><circle cx="17" cy="4" r="2.5" fill="#777"/></svg>`;
const visto = `<svg width="16" height="16" viewBox="0 0 16 16" aria-hidden="true"><path d="M2.5 8.5L6.5 12.5L13.5 4" fill="none" stroke="#5fe0b0" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"/></svg>`;
const linhaDaIlha = (a, texto, cor = "#a1a1a1", fim = "") => `<div style="display:flex;align-items:center;gap:12px;padding:7px 0">${pinguim(a, a.state, 34)}<div style="flex:1;min-width:0"><p style="margin:0;font-weight:600;font-size:14px;line-height:18px;color:#fff">${a.name}</p><p style="margin:0;font-size:13px;line-height:17px;color:${cor}">${texto}</p></div>${fim}</div>`;

const ILHA = {
  thinking: { agentes: ["coder"], direita: [pontos, "Thinking"] },
  working: { agentes: ["coder"], direita: [trabalho("run", 20), "Running"] },
  done: { agentes: ["coder"], direita: [visto, "Done"] },
  kept: { agentes: ["coder"], direita: [`<span style="width:8px;height:8px;border-radius:4px;background:#ff9a4a"></span>`, `<span style="color:#ff9a4a">Needs you</span>`] },
  team: { agentes: ["coder", "architect", "devops"], direita: [pontos, "3 working"] },
};
/** Fechada: o rosto à esquerda da câmera e o que ele faz à direita. */
function ilhaFechada(tipo) {
  const { agentes, direita } = ILHA[tipo], esq = 44 + (agentes.length - 1) * 18, dir = 106, l = esq + RECORTE + dir;
  const rostos = agentes.map((id, i) => `<span style="position:absolute;left:${10 + i * 18}px;top:4px">${pinguim(EQUIPE[id], tipo === "team" ? ["working", "thinking", "working"][i] : tipo === "kept" ? "waiting" : tipo, 24)}</span>`).reverse().join("");
  return `<div class="ilha" style="position:absolute;left:calc(50% - ${esq + RECORTE / 2}px);top:0;width:${l}px;height:32px">${formaDaIlha(l, 32, 12)}${rostos}<span style="position:absolute;right:12px;top:0;height:32px;display:flex;align-items:center;gap:7px;color:#fff;font-size:12px;font-weight:600">${direita[0]}<span>${direita[1]}</span></span></div>`;
}
const botao = (t, claro, tecla) => `<div style="flex:1;border-radius:18px;padding:8px 0;text-align:center;font-size:14px;font-weight:600;background:${claro ? "#f2f2f2" : "#2b2b2b"};color:${claro ? "#111" : "#f2f2f2"}">${t}${tecla ? `<span style="margin-left:9px;font-size:12px;font-weight:500;color:${claro ? "#555" : "#a1a1a1"}">${tecla}</span>` : ""}</div>`;
/** Aberta: sozinha quando um agente precisa de você, ou com o mouse em cima. */
function ilhaAberta(tipo, rosto = "") {
  const larg = 440;
  const [alt, dentro] = {
    waiting: [196, `<div style="display:flex;gap:16px;align-items:center">${rosto}<div style="flex:1;min-width:0"><p style="margin:0;color:#ff9a4a;font-size:13px;font-weight:600">Coder needs you</p><p style="margin:3px 0 0;color:#fff;font-size:16px;line-height:21px;font-weight:600">Can I change guard.go?</p><p style="margin:3px 0 0;color:#a1a1a1;font-size:13px">8 lines added, 1 removed</p></div></div><div style="display:flex;gap:10px;margin-top:14px">${botao("Approve", true)}${botao("Reject")}${botao("Open")}</div>`],
    long: [196, `<div style="display:flex;gap:16px;align-items:center">${rosto}<div style="flex:1;min-width:0"><p style="margin:0;color:#ff9a4a;font-size:13px;font-weight:600">Architect needs you</p><p style="margin:3px 0 0;color:#fff;font-size:16px;line-height:21px;font-weight:600">Can I run a command?</p><p style="margin:3px 0 0;color:#a1a1a1;font-size:13px">Open it to see everything before you answer.</p></div></div><div style="display:flex;gap:10px;margin-top:14px">${botao("Open", true)}</div>`],
    list: [224, linhaDaIlha({ ...EQUIPE.coder, state: "working" }, "Running a command", "#a1a1a1", trabalho("run", 26)) + linhaDaIlha({ ...EQUIPE.architect, state: "thinking" }, "Thinking", "#a1a1a1", pontos) + linhaDaIlha({ ...EQUIPE.devops, state: "done" }, "All 12 tests passed", "#a1a1a1", visto)],
    answer: [170, `<div style="display:flex;gap:16px;align-items:center">${rosto}<div style="flex:1;min-width:0"><p style="margin:0;color:#5fe0b0;font-size:13px;font-weight:600">Coder finished</p><p style="margin:3px 0 0;color:#fff;font-size:14px;line-height:20px">The limit is in place and all 148 tests passed.</p><p style="margin:8px 0 0;color:#4c8dff;font-size:13px;font-weight:600">Open conversation</p></div></div>`],
  }[tipo];
  return `<div class="ilha aberta" style="position:absolute;left:calc(50% - ${larg / 2}px);top:0;width:${larg}px;height:${alt}px">${formaDaIlha(larg, alt, 26)}<div style="position:absolute;left:22px;right:22px;top:42px">${dentro}</div></div>`;
}
/** O topo da tela do Mac, com ou sem câmera. */
function topoDoMac(altura, conteudo, comCamera = true) {
  const menu = (t, p) => `<span style="font-size:12px;color:#fff;font-weight:${p}">${t}</span>`;
  return `<div style="position:relative;height:${altura}px;border-radius:18px;background:#26345f;overflow:hidden"><div style="position:absolute;left:0;right:0;top:0;height:32px;background:#1b2648;display:flex;justify-content:space-between;align-items:center;padding:0 16px"><span style="display:flex;gap:14px">${menu("Editor", 700)}${menu("File", 400)}${menu("Edit", 400)}</span>${menu("14:32", 500)}</div>${comCamera ? `<div style="position:absolute;left:calc(50% - ${RECORTE / 2}px);top:0;width:${RECORTE}px;height:32px">${formaDaIlha(RECORTE, 32, 12)}</div>` : ""}${conteudo}${comCamera ? `<svg width="8" height="8" viewBox="0 0 8 8" style="position:absolute;left:calc(50% - 4px);top:12px" aria-hidden="true"><circle cx="4" cy="4" r="4" fill="#161a2b"/><circle cx="4" cy="4" r="1.6" fill="#2d3a6b"/></svg>` : ""}</div>`;
}
