import { BODIES } from "./cores";
import { createStage, picture } from "./palco";
import { SLOTS, TINTS, type Look, type Slot } from "./pecas";
const $ = <T extends HTMLElement = HTMLElement>(s: string) => document.querySelector<T>(s)!;
const plain = (body: string): Look => ({ body, head: "none", face: "none", neck: "scarf", outfit: "none", hand: "none", tints: {} });
const LOOKS: [string, Look][] = [
  ["Today's Coder", { ...plain("blue"), head: "headphones" }],
  ["Explorer", { body: "teal", head: "trapper", face: "none", neck: "bandana", outfit: "vest", hand: "magnifier", tints: {} }],
  ["Scientist", { body: "ice", head: "none", face: "round", neck: "badge", outfit: "labcoat", hand: "clipboard", tints: {} }],
  ["Detective", { body: "classic", head: "detective", face: "monocle", neck: "scarf", outfit: "none", hand: "magnifier", tints: { neck: "#8a5a3c" } }],
  ["Skier", { body: "orange", head: "beanie", face: "goggles", neck: "none", outfit: "puffer", hand: "none", tints: { head: "#2f6bff", outfit: "#2f6bff" } }],
  ["Builder", { body: "pink", head: "hardhat", face: "none", neck: "none", outfit: "overalls", hand: "wrench", tints: {} }],
  ["Chef", { body: "red", head: "chef", face: "none", neck: "bandana", outfit: "none", hand: "empty", tints: { neck: "#2f6bff" } }],
  ["Artist", { body: "violet", head: "beret", face: "none", neck: "scarf", outfit: "overalls", hand: "brush", tints: { neck: "#ffc22e", outfit: "#252a44" } }],
  ["Executive", { body: "gold", head: "none", face: "sunglasses", neck: "tie", outfit: "suit", hand: "empty", tints: { neck: "#e5484d" } }],
  ["Streamer", { body: "mint", head: "headphones", face: "glasses", neck: "none", outfit: "hoodie", hand: "none", tints: { outfit: "#8a4fd0" } }],
  ["Casual", { body: "blush", head: "cap", face: "none", neck: "none", outfit: "hoodie", hand: "empty", tints: { head: "#252a44", outfit: "#f2f2f2" } }],
  ["Royal", { body: "violet", head: "crown", face: "none", neck: "bowtie", outfit: "suit", hand: "empty", tints: { outfit: "#8a4fd0" } }],
];
const q = new URLSearchParams(location.search);
let look: Look = structuredClone((LOOKS.find(([n]) => n === q.get("look")) ?? LOOKS[4]!)[1]), tab = q.get("tab") ?? "looks"; const past: Look[] = [];
const stage = createStage($("#stage"), look), calm = matchMedia("(prefers-reduced-motion: reduce)").matches;
const button = (text: string, pressed: boolean, act: () => void, className = "") => { const b = document.createElement("button"); b.type = "button"; b.className = className; b.textContent = text; b.setAttribute("aria-pressed", String(pressed)); b.onclick = act; return b; };
function wear(next: Look, note = "") { past.push(look); look = structuredClone(next); stage.setLook(look); $("#note").textContent = note; show(); }

let round = 0;
function show() {
  const top = $("#items").scrollTop, focused = (document.activeElement as HTMLElement | null)?.dataset.key, mine = ++round, later: (() => void)[] = [];
  $("#tabs").replaceChildren(...[["looks", "Looks"], ["body", "Color"], ...Object.entries(SLOTS).map(([id, { name }]) => [id, name])].map(([id, name]) => { const b = button(name!, tab === id, () => { tab = id!; $("#items").scrollTop = 0; show(); }); b.dataset.key = "tab" + id; return b; }));
  const box: HTMLElement[] = [], grid = document.createElement("div"); grid.className = "grid";
  const card = (key: string, name: string, pressed: boolean, isNew: boolean, source: () => string, act: () => void) => { const b = button("", pressed, act, "card"), img = new Image(), label = document.createElement("span"); b.dataset.key = key; img.alt = ""; label.textContent = name; b.append(img, label); if (isNew) { const t = document.createElement("i"); t.textContent = "New"; b.append(t); } later.push(() => (img.src = source())); grid.append(b); };
  if (tab === "looks") for (const [name, l] of LOOKS) card(name, name, JSON.stringify(l) === JSON.stringify(look), false, () => picture(l, "all"), () => wear(l, `${name} applied. Change any part you like.`));
  else if (tab === "body") for (const [id, { name, isNew }] of Object.entries(BODIES)) card(id, name, look.body === id, !!isNew, () => picture({ ...look, body: id }, "avatar"), () => wear({ ...look, body: id }));
  else {
    const slot = tab as Slot, worn = SLOTS[slot].items[look[slot]]!;
    if (worn.tint) { const d = document.createElement("div"), p = document.createElement("p"), row = document.createElement("div"), current = look.tints[slot] ?? worn.tint; d.className = "tints"; row.className = "row"; p.textContent = `${worn.name} color`; row.setAttribute("role", "group"); row.setAttribute("aria-label", p.textContent);
      for (const c of TINTS.includes(worn.tint) ? TINTS : [worn.tint, ...TINTS]) { const b = button("", c === current, () => wear({ ...look, tints: { ...look.tints, [slot]: c } }), "dot"); b.style.background = c; b.dataset.key = c; b.setAttribute("aria-label", c); row.append(b); } d.append(p, row); box.push(d); }
    for (const [id, { name, isNew }] of Object.entries(SLOTS[slot].items)) card(id, name, look[slot] === id, !!isNew, () => picture({ ...look, ...(slot !== "hand" ? { hand: "empty" } : {}), [slot]: id, tints: { ...look.tints, [slot]: id === look[slot] ? look.tints[slot] : undefined } }, slot), () => { const tints = { ...look.tints }; delete tints[slot]; wear({ ...look, [slot]: id, tints }); });
  }
  box.push(grid); $("#items").replaceChildren(...box); $("#items").scrollTop = top; if (focused) document.querySelector<HTMLElement>(`[data-key="${focused}"]`)?.focus({ preventScroll: true });
  $<HTMLButtonElement>("#undo").disabled = !past.length;
  later.push(() => { for (const s of ["#a1", "#a2"]) $<HTMLImageElement>(s).src = picture(look, "avatar"); });
  later.unshift(later.pop()!); const next = () => { if (mine !== round) return; later.shift()?.(); if (later.length) setTimeout(next); else document.body.dataset.ready = "1"; }; delete document.body.dataset.ready; next();
}
const STATES = [["idle", "Resting"], ["thinking", "Thinking"], ["working", "Working"], ["waiting", "Waiting"], ["done", "Done"]] as const;
function showStates(on: string) { $("#states").replaceChildren(...STATES.map(([id, name]) => button(name, id === on, () => { stage.setState(id); showStates(id); $("#sizes small").textContent = name; }))); }
const pick = <T,>(list: T[]) => list[Math.floor(Math.random() * list.length)]!;
$("#surprise").onclick = () => { const next: Look = { ...plain(pick(Object.keys(BODIES))), tints: {} }; for (const s of Object.keys(SLOTS) as Slot[]) { next[s] = Math.random() < ({ head: 0.85, face: 0.4, neck: 0.55, outfit: 0.75, hand: 0.35 })[s] ? pick(Object.keys(SLOTS[s].items)) : "none"; if (SLOTS[s].items[next[s]]?.tint) next.tints[s] = pick(TINTS); } wear(next, "Not quite? Try again or undo."); };
$("#undo").onclick = () => { const before = past.pop(); if (before) { look = before; stage.setLook(look); $("#note").textContent = ""; show(); } };
$("#done").onclick = () => ($("#note").textContent = "Mockup: nothing is saved yet.");
for (const b of document.querySelectorAll<HTMLElement>("[data-turn]")) b.onclick = () => stage.turnBy(Number(b.dataset.turn));
const host = $("#stage"); let held: number | undefined;
host.onpointerdown = (e) => { if (!(e.target as HTMLElement).closest("button")) { held = e.clientX; host.setPointerCapture(e.pointerId); } };
host.onpointermove = (e) => { if (held !== undefined) { stage.turnBy((e.clientX - held) * 0.011); held = e.clientX; } else { const r = host.getBoundingClientRect(); stage.lookAt({ x: ((e.clientX - r.left) / r.width) * 2 - 1, y: 0.6 - ((e.clientY - r.top) / r.height) * 1.6 }); } };
host.onpointerup = host.onpointercancel = () => (held = undefined); host.onpointerleave = () => stage.lookAt(undefined);
showStates("idle"); show();
let still = 0; (function loop() { const t = performance.now() / 1000; if (!calm || still++ < 4 || t % 1 < 0.05) stage.draw(t); requestAnimationFrame(loop); })();
Object.assign(window, { stage, picture, wear, LOOKS, SLOTS, BODIES, plain });
