// folha de 11 quadros: 0-7 andando, 8 parado, 9 com frio, 10 piscando (parado)
import {T,pinguim,ceu,mat,malha,sol,cachecol} from "./base.js";
import {WebGLPathTracer} from "three-gpu-pathtracer";
const a=window.ARG,Q=360,AM=window.OP==="final"?110:24;
export default async()=>{
 const r=new T.WebGLRenderer({antialias:true,alpha:true,preserveDrawingBuffer:true});r.setSize(Q,Q);r.toneMapping=T.NeutralToneMapping;
 const p=new WebGLPathTracer(r);p.bounces=6;p.filterGlossyFactor=.6;p.minSamples=1;p.fadeDuration=0;p.renderDelay=0;p.dynamicLowRes=false;p.rasterizeScene=false;
 const gl=r.getContext(),px=new Uint8Array(4),folha=document.createElement("canvas");folha.width=Q*11;folha.height=Q;const g=folha.getContext("2d"),t0=performance.now();
 const env=ceu("#3b5fd0","#ffd2bd",.62),E=new T.SphereGeometry(1,48,32),lar=mat("#ff8a2b",{roughness:.38});
 for(let q=0;q<11;q++){
  const anda=q<8,f=q/8*Math.PI*2,frio=q===9,s0=anda?Math.sin(f):0;
  const c=new T.Scene();c.environment=env;c.environmentIntensity=1.1;c.background=null;c.add(sol("#ffb27a",4.2,[-14,8,9]));
  const G=pinguim(a,{pes:false,braco:anda?[.55+s0*.28,.55-s0*.28]:frio?[.02,.02]:[.42,.42]});
  if(a==="logo")G.add(cachecol());
  if(frio){for(const b of G.children)if(b.isGroup&&Math.abs(Math.abs(b.position.x)-.93)<.01){const s=Math.sign(b.position.x);b.position.set(s*.86,.08,.34);b.rotation.set(-1.0,0,-s*.42)}}
  if(q===10)for(const i of[1,5]){G.children[i].scale.y=.022;G.children[i+1].visible=G.children[i+2].visible=false}
  const corpo=new T.Group();corpo.add(G);corpo.position.y=anda?Math.abs(Math.cos(f))*.07:frio?-.07:0;corpo.rotation.z=s0*.085;corpo.rotation.x=anda?.06:frio?.09:0;
  const P=new T.Group();P.add(corpo);
  for(const s of[-1,1]){const fase=f+(s>0?0:Math.PI),z=anda?Math.sin(fase)*.25:0,y=anda?Math.max(0,Math.cos(fase))*.2:0;for(const d of[-1,0,1])P.add(malha(E,lar,[s*.40+d*.12,-1.15+y,.46-Math.abs(d)*.05+z],[-y*1.2,d*.25,0],[.10,.075,.27]))}
  P.rotation.y=.95;c.add(P);
  const k=new T.PerspectiveCamera(22,1,.1,100);k.position.set(0,.55,9.6);k.lookAt(0,.10,0);
  c.updateMatrixWorld(true);k.updateMatrixWorld(true);p.setScene(c,k);while(p.samples<AM){p.renderSample();gl.readPixels(0,0,1,1,gl.RGBA,gl.UNSIGNED_BYTE,px);if(Math.floor(p.samples)%8===0)await new Promise(z=>setTimeout(z,0))}
  g.drawImage(r.domElement,q*Q,0);window.am=q}
 window.info=Math.round(performance.now()-t0)+"ms";return folha.toDataURL("image/png").split(",")[1]}
