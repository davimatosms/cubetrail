// Fotografa os retratos em close. Uso: node design/telas/avatar/fotografa.mjs <pasta de saída>
import { execFileSync, spawn } from "node:child_process";
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
const AQUI = import.meta.dirname, RAIZ = AQUI + "/../../..", SAIDA = process.argv[2], tmp = mkdtempSync(tmpdir() + "/retrato-");
mkdirSync(SAIDA, { recursive: true });
execFileSync(RAIZ + "/web/node_modules/.bin/rolldown", [AQUI + "/retrato.ts", "--file", tmp + "/r.js", "--format", "iife", "--name", "R"], { cwd: RAIZ + "/web", stdio: ["ignore", "ignore", "inherit"] });
writeFileSync(tmp + "/r.html", '<!doctype html><meta charset=utf-8><script src="r.js"></script>');
const ch = spawn("/Applications/Google Chrome.app/Contents/MacOS/Google Chrome", ["--headless=new", "--use-angle=metal", "--enable-gpu", "--allow-file-access-from-files", "--remote-debugging-port=0", "--user-data-dir=" + tmp + "/p", "file://" + tmp + "/r.html"], { stdio: ["ignore", "ignore", "pipe"] });
const porta = await new Promise((ok) => ch.stderr.on("data", (d) => { const m = /:(\d+)\/devtools/.exec(d); if (m) ok(m[1]); }));
const alvo = (await (await fetch(`http://127.0.0.1:${porta}/json`)).json()).find((t) => t.type === "page"), w = new WebSocket(alvo.webSocketDebuggerUrl);
await new Promise((ok) => (w.onopen = ok));
let id = 0; const js = (expression) => new Promise((ok) => { const n = ++id; const f = ({ data }) => { const r = JSON.parse(data); if (r.id === n) { w.removeEventListener("message", f); ok(r.result); } }; w.addEventListener("message", f); w.send(JSON.stringify({ id: n, method: "Runtime.evaluate", params: { expression } })); });
for (let i = 0; !(await js("typeof retrato")).result.value.includes("function"); i++) { if (i > 100) { ch.kill(); throw new Error("a página não carregou"); } await new Promise((r) => setTimeout(r, 100)); }
const TIME = { architect: ["violet", "beret"], coder: ["blue", "headphones"], reviewer: ["teal", "glasses"], devops: ["pink", "hardhat"], personal: ["ice", "none"] };
const tira = async (nome, ...a) => { const r = await js(`retrato(${a.map((v) => JSON.stringify(v) ?? "undefined").join(",")})`); if (!r.result.value) throw new Error(JSON.stringify(r).slice(0, 600)); writeFileSync(`${SAIDA}/${nome}.png`, Buffer.from(r.result.value.split(",")[1], "base64")); };
for (const [n, look] of Object.entries(TIME)) for (const e of ["idle", "thinking", "working", "waiting", "done", "error"]) await tira(`${n}-${e}`, ...look, e);
for (const [n, look] of Object.entries(TIME)) { await tira(`${n}-pisca`, ...look, "idle", 1.2, undefined, true); await tira(`${n}-esquerda`, ...look, "idle", 1.2, [-1, 0.2]); await tira(`${n}-direita`, ...look, "idle", 1.2, [1, 0.2]); }
for (const [c, a] of [["lime", "gradcap"], ["red", "bowtie"]]) await tira(`outro-${c}`, c, a, "idle");
// prévia do movimento, 9 s
const fps = 30, ff = spawn("ffmpeg", ["-v", "error", "-y", "-f", "image2pipe", "-framerate", String(fps), "-c:v", "mjpeg", "-i", "-", "-c:v", "libx264", "-crf", "16", "-pix_fmt", "yuv420p", "-movflags", "+faststart", SAIDA + "/movimento.mp4"], { stdio: ["pipe", "inherit", "inherit"] });
for (let q = 0; q < 9 * fps; q++) { const r = await js(`quadro(${q / fps},${fps})`); ff.stdin.write(Buffer.from(r.result.value.split(",")[1], "base64")); }
ff.stdin.end(); await new Promise((ok) => ff.on("close", ok));
ch.kill(); await new Promise((r) => ch.on("exit", r)); rmSync(tmp, { recursive: true, force: true });
