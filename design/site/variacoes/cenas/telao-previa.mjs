// node telao-previa.mjs <pasta de ferramentas> <saida.html>
import {readFileSync,writeFileSync} from "node:fs";import {createRequire} from "node:module";
const [ferr,saida]=process.argv.slice(2);const {rolldown}=await import(createRequire(ferr+"/x.js").resolve("rolldown"));
const b=await rolldown({input:"telao-previa.js",logLevel:"warn"}),{output}=await b.generate({format:"es",minify:true});
const q="data:image/jpeg;base64,"+readFileSync("telao-video.jpg").toString("base64");
const html=`<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>CubeTrail, prévia do telão</title><style>
body{margin:0;background:#fbf8ff;color:#1b1740;font-family:"Mona Sans",Inter,system-ui,sans-serif}h2{font-size:clamp(2.4rem,5vw,4.5rem);letter-spacing:-.04em;line-height:1.05;font-weight:600;margin:0;max-width:16ch;text-align:center}
.vizinha{min-height:100vh;display:grid;place-content:center;justify-items:center;gap:20px;padding:20px}.vizinha p{color:#5a5680;margin:0}
#telao{height:650vh;background:#0b1236}#palco{position:sticky;top:0;height:100vh;height:100svh;overflow:hidden}#palco>*{position:absolute}canvas,video{inset:0;width:100%;height:100%;object-fit:cover}
@media(max-aspect-ratio:16/9){video{object-fit:contain}}video{opacity:0;transition:opacity .35s;pointer-events:none}video.on{opacity:1}#titulo{top:12%;left:0;right:0;margin:auto;color:#fff;max-width:none;padding:0 16px}
#som{bottom:5%;left:50%;translate:-50% 0;min-height:56px;padding:0 30px;border:0;border-radius:28px;background:#fff;color:#1b1740;font:600 1.1rem inherit;font-family:inherit;opacity:0;visibility:hidden;transition:opacity .3s;cursor:pointer}#som.on{opacity:1;visibility:visible}
#leg{left:16px;bottom:16px;padding:6px 12px;border-radius:14px;background:rgb(0 0 0/.55);color:#fff;font-size:.85rem}
@media(prefers-reduced-motion:reduce){#telao{height:100vh}}</style>
<div class="vizinha"><h2>Meet your climbing team.</h2><p>Prévia: role a página para baixo</p></div>
<section id="telao" aria-labelledby="titulo"><div id="palco"><canvas aria-hidden="true"></canvas><video src="CubeTrail-apresentacao-v2.mp4#t=3" muted playsinline preload="auto"></video><h2 id="titulo">See the climb in 52 seconds.</h2><button id="som">Play with sound</button><div id="leg"></div></div></section>
<div class="vizinha"><h2>You ask once. They split the work.</h2><p>Aqui continua o site</p></div>
<script>window.QUADRO="${q}"</script><script type="module">${output[0].code.replaceAll("</script","<\\/script")}</script></html>`;
writeFileSync(saida,html);console.log(Math.round(html.length/1024)+" KB");
