import {T} from "./base.js";
import {criaCena,poeCamera,luz,legenda} from "./telao-cena.js";
const secao=document.querySelector("#telao"),tela=document.querySelector("canvas"),leg=document.querySelector("#leg"),filme=document.querySelector("video"),titulo=document.querySelector("#titulo"),botao=document.querySelector("#som"),parado=matchMedia("(prefers-reduced-motion: reduce)").matches;
const im=new Image();im.src=window.QUADRO;await im.decode();const v=new T.Texture(im);v.colorSpace=T.SRGBColorSpace;v.needsUpdate=true;
const r=new T.WebGLRenderer({canvas:tela,antialias:true});r.toneMapping=T.ACESFilmicToneMapping;r.toneMappingExposure=1.25;r.shadowMap.enabled=true;r.shadowMap.type=T.PCFShadowMap;
const {cena,atualiza,lua}=criaCena(v,{leve:true}),k=new T.PerspectiveCamera(33,16/9,.1,300),hemi=new T.HemisphereLight("#9fb2ff","#c6cdf2",1.5);cena.add(hemi);
lua.castShadow=true;lua.shadow.mapSize.set(2048,2048);Object.assign(lua.shadow.camera,{left:-14,right:14,top:12,bottom:-8,near:.5,far:60});lua.shadow.bias=-.0006;lua.shadow.normalBias=.03;
cena.traverse(o=>{if(o.isMesh&&o.position.z>-20){o.receiveShadow=true;o.castShadow=!o.material.emissiveIntensity||o.material.emissiveIntensity<2}});
function mede(){const l=innerWidth,a=innerHeight;r.setPixelRatio(Math.min(devicePixelRatio,1.5));r.setSize(l,a,false)}addEventListener("resize",()=>{mede();ultimo=-1});mede();
const alvo=()=>{const b=secao.getBoundingClientRect();return Math.min(1,Math.max(0,-b.top/(b.height-innerHeight)))};
function desenha(p){atualiza(p);poeCamera(k,p,innerWidth/innerHeight);const L=luz(p);hemi.intensity=1.5-.95*L;tela.style.filter=`grayscale(${1-L})`;r.render(cena,k);
 titulo.style.opacity=p<.10?1:Math.max(0,1-(p-.10)/.07);leg.textContent=Math.round(p*100)+"% · "+legenda(p);
 const no=p>.965;filme.classList.toggle("on",no);botao.classList.toggle("on",no);if(no&&filme.paused&&!parado)filme.play().catch(()=>{});if(!no&&!filme.paused){filme.pause();filme.muted=true;filme.currentTime=3;botao.textContent="Play with sound"}}
botao.onclick=()=>{filme.muted=!filme.muted;if(!filme.muted){filme.currentTime=0}filme.play();botao.textContent=filme.muted?"Play with sound":"Mute"};
let atual=parado?1:alvo(),ultimo=-1,antes=performance.now();window.vai=p=>{desenha(p);ultimo=-1;window.fixo=true};
function anda(t){const dt=Math.min(.1,(t-antes)/1000);antes=t;if(!window.fixo){const a=parado?1:alvo();atual+=(a-atual)*(1-Math.exp(-dt*7));if(Math.abs(a-atual)<.00005)atual=a;if(atual!==ultimo){desenha(atual);ultimo=atual}}requestAnimationFrame(anda)}
requestAnimationFrame(anda);window.pronto=true;
