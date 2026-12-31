// recortes do Mestre com fundo transparente: node faz.mjs mestre <saida> final [poses]
import {T,ceu,mat,malha,sol} from "./base.js";
import {MESTRES} from "./personagens.js";
import {WebGLPathTracer} from "three-gpu-pathtracer";
const Q=760,AM=window.OP==="final"?90:36,ns=(window.ARG||"parado,alcanca,puxa,reverencia").split(",");
export default async()=>{
 const r=new T.WebGLRenderer({antialias:true,alpha:true,preserveDrawingBuffer:true});r.setSize(Q,Q);r.toneMapping=T.NeutralToneMapping;
 const p=new WebGLPathTracer(r);p.bounces=6;p.filterGlossyFactor=.6;p.minSamples=1;p.fadeDuration=0;p.renderDelay=0;p.dynamicLowRes=false;p.rasterizeScene=false;
 const gl=r.getContext(),px=new Uint8Array(4),f=document.createElement("canvas");f.width=Q*ns.length;f.height=Q;const g=f.getContext("2d"),t0=performance.now();
 const env=ceu("#aebcff","#ffe6dc",.62);
 for(let i=0;i<ns.length;i++)for(const[j,giro]of[.72].entries()){
  const c=new T.Scene();c.environment=env;c.environmentIntensity=1.1;c.background=null;c.add(sol("#ffd9b8",2.6,[-8,14,14]));
  const G=MESTRES[ns[i]]();G.rotation.y=giro;c.add(G);
  const k=new T.PerspectiveCamera(26,1,.1,100);k.position.set(0,1.9,9.6);k.lookAt(0,1.45,0);
  c.updateMatrixWorld(true);k.updateMatrixWorld(true);p.setScene(c,k);while(p.samples<AM){p.renderSample();gl.readPixels(0,0,1,1,gl.RGBA,gl.UNSIGNED_BYTE,px);if(Math.floor(p.samples)%8===0)await new Promise(z=>setTimeout(z,0))}
  g.drawImage(r.domElement,i*Q,j*Q);window.am=i+"/"+j}
 window.info=Math.round(performance.now()-t0)+"ms";return f.toDataURL("image/png").split(",")[1]}
