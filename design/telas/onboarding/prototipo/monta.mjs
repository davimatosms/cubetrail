import { build } from "../../../../web/node_modules/vite/dist/node/index.js"; import { readFileSync as l, writeFileSync as g, readdirSync } from "node:fs";
import { fileURLToPath } from "node:url";
// Junta o protótipo aprovado em um arquivo só. Uso: node design/telas/onboarding/prototipo/monta.mjs <arquivo.html>
const P=fileURLToPath(new URL(".",import.meta.url)).replace(/\/$/,""), W=fileURLToPath(new URL("../../../../web",import.meta.url)), SAIDA=process.argv[2];
if(!SAIDA) throw new Error("diga onde gravar o .html");
await build({ root:P, configFile:false, logLevel:"error", base:"./", resolve:{ alias:[{find:/^@\//,replacement:W+"/src/"},{find:/^three$/,replacement:W+"/node_modules/three"},{find:"@fontsource-variable/inter",replacement:W+"/node_modules/@fontsource-variable/inter/index.css"}] }, build:{ outDir:SAIDA+".partes", emptyOutDir:true, assetsInlineLimit:1e8, chunkSizeWarningLimit:9e9 } });
const D=SAIDA+".partes/assets/", a=readdirSync(D), js=l(D+a.find(f=>f.endsWith(".js")),"utf8").replaceAll("</script","<\\/script"), css=l(D+a.find(f=>f.endsWith(".css")),"utf8");
let h=l(SAIDA+".partes/index.html","utf8").replace(/<script type="module"[^>]*><\/script>/,"").replace(/<link rel="stylesheet"[^>]*>/,()=>"<style>"+css+"</style>").replace("</body>",()=>'<script type="module">'+js+"</script></body>");
g(SAIDA,h); console.log(Math.round(h.length/1024)+" KB");
