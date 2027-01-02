// Junta o protótipo em um arquivo só. Uso: node design/telas/pinguins/prototipo/monta.mjs <arquivo.html>
import { build } from "../../../../web/node_modules/vite/dist/node/index.js";
import { cpSync, mkdtempSync, readFileSync, readdirSync, rmSync, writeFileSync } from "node:fs"; import { tmpdir } from "node:os"; import { fileURLToPath } from "node:url";
const P = fileURLToPath(new URL(".", import.meta.url)).replace(/\/$/, ""), W = fileURLToPath(new URL("../../../../web", import.meta.url)), SAIDA = process.argv[2]; if (!SAIDA) throw new Error("diga onde gravar o .html");
// O pinguim do app, com três encaixes que ele ainda não tem: cores novas, sem cachecol fixo, e a mão livre para um item.
const T = mkdtempSync(tmpdir() + "/penguin3d-"), troca = (s, a, b) => { if (s.split(a).length !== 2) throw new Error("não achei uma vez: " + a); return s.replace(a, () => b); };
cpSync(W + "/src/shared/penguin3d", T, { recursive: true }); let s = readFileSync(T + "/penguin.ts", "utf8");
s = troca(s, 'if (accessory !== "bowtie") body.add(createScarf(colors.scarf));', "");
s = troca(s, "const colors = COLORS[color];", "const colors = BODIES[color]!, holds = (arguments[0] as any).holds;");
s = troca(s, "const wing = mesh(SPHERE, wingPaint);", 'const wing = mesh(SPHERE, wingPaint); wing.name = "wing";');
s = troca(s, "body.add(laptop, mug, cloud);", 'laptop.name = "laptop"; cloud.name = "cloud"; body.add(laptop, mug, cloud);');
s = troca(s, "const pose = POSES[state];", 'const pose: Pose = holds && state === "idle" ? { left: [1.2, -0.52, 0.18], right: holds === "empty" ? [1.2, -0.52, 0.18] : [0.98, -0.2, 0.86] } : POSES[state];');
s = 'import { BODIES } from "' + P + '/cores";\n' + s; writeFileSync(T + "/penguin.ts", s);
await build({ root: P, configFile: false, logLevel: "error", base: "./", resolve: { alias: [{ find: "@penguin", replacement: T }, { find: /^three\/addons\//, replacement: W + "/node_modules/three/examples/jsm/" }, { find: /^three$/, replacement: W + "/node_modules/three/build/three.module.js" }, { find: "@fontsource-variable/inter", replacement: W + "/node_modules/@fontsource-variable/inter/index.css" }] }, build: { outDir: SAIDA + ".partes", emptyOutDir: true, assetsInlineLimit: 1e8, chunkSizeWarningLimit: 9e9 } });
const D = SAIDA + ".partes/assets/", a = readdirSync(D), js = readFileSync(D + a.find((f) => f.endsWith(".js")), "utf8").replaceAll("</script", "<\\/script"), css = readFileSync(D + a.find((f) => f.endsWith(".css")), "utf8");
writeFileSync(SAIDA, readFileSync(SAIDA + ".partes/index.html", "utf8").replace(/<script type="module"[^>]*><\/script>/, "").replace(/<link rel="stylesheet"[^>]*>/, () => "<style>" + css + "</style>").replace("</body>", () => '<script type="module">' + js + "</script></body>"));
for (const d of [T, SAIDA + ".partes"]) rmSync(d, { recursive: true, force: true }); console.log("pronto");
