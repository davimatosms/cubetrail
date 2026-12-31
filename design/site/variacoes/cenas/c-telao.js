// quadros-chave da seção do vídeo: node faz.mjs telao <saida> [final] [quadro,quadro]
import {T,ceu,mat,malha,sol,fbm,ruido,ss} from "./base.js";
import {MESTRES} from "./personagens.js";
import {WebGLPathTracer} from "three-gpu-pathtracer";
const FINAL=window.OP==="final",W=FINAL?1600:800,H=W*9/16,AM=FINAL?140:40,PI=Math.PI;
const LT=8,AT=4.5,TOPO=5.9;
// mestre: posição, giro e pose; aberto: quanto do pano desceu; luz: brilho da tela; cam: de, para, abertura do ângulo
const QUADROS={
 1:{pose:"parado",m:[-2.3,3.6],giro:PI-.35,aberto:.02,luz:0,cam:[[-.9,1.7,20.5],[0,4.25,0],33]},
 2:{pose:"alcanca",m:[-6.25,-.55],giro:.72,aberto:.05,luz:0,cam:[[-6.9,1.5,10.6],[-3.7,3.35,0],37]},
 3:{pose:"puxa",m:[-6.25,-.55],giro:.72,aberto:.60,onda:1,luz:0,cam:[[-4.4,1.3,13.6],[-1.75,3.25,0],35]},
 4:{pose:"reverencia",m:[-6.55,1.3],giro:.75,aberto:1,luz:1.05,cam:[[-2.6,1.7,15.4],[-1.35,3.35,0],34]},
 5:{pose:"parado",m:[-6.2,1.0],giro:1.9,aberto:1,luz:1.05,cam:[[0,3.65,7.5],[0,3.65,0],33]},
};
const MAO={alcanca:[[.80,1.98,1.52],[.72,1.25,1.60]],puxa:[[.78,1.55,1.30],[.68,.98,1.42]]};
const curva=(p,r)=>new T.TubeGeometry(new T.CatmullRomCurve3(p),90,r,10);
const neve=(x,z)=>.34*fbm(x*.09,z*.09,3)-.10*Math.exp(-(x*x+z*z)/90)+.5*ss(8,40,-z)*Math.max(0,fbm(x*.05,z*.05,2)+.3);
// montanhas de verdade, já com a cor da névoa: quanto mais longe, mais perto da cor do horizonte
function serra(z,alto,cor,sem){const g=new T.PlaneGeometry(190,34,520,110);g.rotateX(-PI/2);const V=g.attributes.position;for(let i=0;i<V.count;i++){const x=V.getX(i),d=V.getZ(i),e=Math.max(0,1-Math.abs(d)/17);let k=0,a=.55,f=.045;for(let o=0;o<6;o++){k+=a*(1-Math.abs(ruido(x*f+sem*9,d*f*1.3+sem,o*5.1))*1.9);a*=.48;f*=2.07}
 const vale=.42+.58*ss(4,46,Math.abs(x-6));V.setY(i,alto*Math.pow(e,.8)*Math.max(0,k)*vale-1.2)}g.computeVertexNormals();return malha(g,mat(cor,{roughness:.95}),[0,0,z])}
const brilho=(cor,forca)=>mat("#000",{emissive:cor,emissiveIntensity:forca,roughness:1});
function monta(q,video){
 const c=new T.Scene();c.environment=ceu("#18265e","#5a6bb0",.55);c.environmentIntensity=q.luz?.34:.62;c.background=ceu("#02040f","#3d4d96",.42);c.backgroundIntensity=q.luz?.7:.9;
 c.add(sol("#b4caff",q.luz?.75:1.9,[-13,10,3]));
 // lampião no poste: a luz quente que mostra o Mestre
 const lx=-LT/2-.42,lz=.62,ly=3.75,quente=new T.PointLight("#ffae62",q.luz?26:30,0,2);quente.position.set(lx-.55,ly-.2,lz+1.1);c.add(quente);
 c.add(malha(new T.SphereGeometry(.24,36,24),brilho("#ffb469",3.2),[lx,ly,lz],[0,0,0],[1,1.18,1]));for(const y of[-.29,.29])c.add(malha(new T.CylinderGeometry(.13,.13,.06,28),mat("#3a2418"),[lx,ly+y,lz]));c.add(malha(curva([new T.Vector3(lx,ly+.95,.05),new T.Vector3(lx,ly+.98,.4),new T.Vector3(lx,ly+.9,lz),new T.Vector3(lx,ly+.3,lz)],.022),mat("#3a2418")));
 for(let i=0;i<150;i++){const a=(ruido(i*1.37,2.2)*2.6),b=.10+.62*Math.abs(ruido(i*2.11,7.7))*1.7,R=120;c.add(malha(new T.SphereGeometry(.09+.13*Math.abs(ruido(i*.7,4.4)),6,5),brilho("#cfdcff",.9),[Math.sin(a)*Math.cos(b)*R,Math.sin(b)*R,-Math.cos(a)*Math.cos(b)*R]))}
 // a tela acesa ilumina a neve e o Mestre
 if(q.luz)for(const x of[-3,0,3]){const e=new T.SpotLight("#a9c6ff",70,0,1.25,1,2);e.position.set(x,3.4,.5);e.target.position.set(x*1.35,-.6,6);c.add(e,e.target)}
 const g=new T.PlaneGeometry(150,110,420,320);g.rotateX(-PI/2);const V=g.attributes.position;for(let i=0;i<V.count;i++)V.setY(i,neve(V.getX(i),V.getZ(i)));g.computeVertexNormals();c.add(malha(g,mat("#e8edff",{roughness:.82}),[0,0,0]));
 c.add(serra(-74,30,"#5a69a8",1.7),serra(-50,15,"#46548f",4.3));
 const md=mat("#8a5a3a",{roughness:.55}),ver=mat("#b8304f",{roughness:.5}),our=mat("#e8b64a",{roughness:.25,metalness:.85});
 const px=LT/2+.42,add=(...o)=>c.add(malha(...o));
 for(const l of[-1,1]){const b=neve(l*px,0)-.3;add(new T.CylinderGeometry(.13,.17,TOPO+.55-b,28),md,[l*px,(TOPO+.55+b)/2,0]);add(new T.SphereGeometry(.19,28,20),our,[l*px,TOPO+.62,0]);
  add(new T.SphereGeometry(.62,40,24),mat("#e8edff",{roughness:.85}),[l*px,b+.22,.05],[0,0,0],[1.25,.42,1])}
 const rr=.30-.13*q.aberto;add(new T.CylinderGeometry(rr,rr,LT+.35,48),mat("#efeaf8",{roughness:.8}),[0,TOPO+.12,0],[0,0,PI/2]);
 add(new T.CylinderGeometry(.075,.075,LT+1.5,24),md,[0,TOPO+.12,0],[0,0,PI/2]);for(const l of[-1,1])add(new T.CylinderGeometry(rr+.09,rr+.09,.10,48),ver,[l*(LT/2+.2),TOPO+.12,0],[0,0,PI/2]);
 // o pano
 const h=Math.max(.05,AT*q.aberto),n=140,p=new T.PlaneGeometry(LT,h,n,90),P=p.attributes.position,zo=(x,y)=>{const t=(h/2-y)/h,a=q.onda??0;return a*(.20*Math.sin(x*.9+1.1)*t+.10*Math.sin(x*2.3-t*4)*t*t+.30*t*t)};
 for(let i=0;i<P.count;i++)P.setZ(i,zo(P.getX(i),P.getY(i)));p.computeVertexNormals();
 const pano=q.luz?mat("#000",{roughness:1,emissive:"#ffffff",emissiveMap:video,emissiveIntensity:q.luz}):mat("#f1edfb",{roughness:.88,side:T.DoubleSide});
 add(p,pano,[0,TOPO-h/2,.02+rr]);const bx=[];for(let x=-LT/2-.12;x<=LT/2+.12;x+=.4)bx.push(new T.Vector3(x,TOPO-h,.02+rr+zo(x,-h/2)));c.add(malha(curva(bx,.085),ver));
 // roldana, corda e Mestre
 const rx=-px-.42;add(new T.TorusGeometry(.23,.075,18,48),our,[rx,TOPO+.12,.06]);add(new T.CylinderGeometry(.19,.19,.10,32),md,[rx,TOPO+.12,.06],[PI/2,0,0]);
 const G=MESTRES[q.pose]();if(MAO[q.pose])G.remove(G.children.at(-1)); // a corda dos recortes sai: aqui ela passa pela roldana
 const[mx,mz]=q.m;G.rotation.y=q.giro;G.position.set(mx,neve(mx,mz)+.01,mz);G.updateMatrixWorld(true);c.add(G);
 const cor=mat("#d9b77c",{roughness:.9}),ini=new T.Vector3(rx-.23,TOPO+.10,.06),pts=[new T.Vector3(rx,TOPO+.37,.06),new T.Vector3(rx-.17,TOPO+.29,.06),ini];
 if(MAO[q.pose]){const[a,b]=MAO[q.pose].map(v=>G.localToWorld(new T.Vector3(...v)));pts.push(...[.2,.4,.6,.8].map(t=>ini.clone().lerp(a,t)),a,b,new T.Vector3(b.x+.05,b.y-.55,b.z+.04),new T.Vector3(b.x+.22,neve(b.x+.2,b.z)+.09,b.z+.25),new T.Vector3(b.x+.75,neve(b.x+.75,b.z+.4)+.06,b.z+.5))}
 else pts.push(new T.Vector3(rx-.24,5,.07),new T.Vector3(rx-.25,3.6,.08),new T.Vector3(rx-.18,1.5,.10),new T.Vector3(rx-.15,.9,.12));
 c.add(malha(new T.TubeGeometry(new T.CatmullRomCurve3(pts,false,'centripetal'),200,.05,12),cor));
 return c}
export default async()=>{
 const r=new T.WebGLRenderer({antialias:true,preserveDrawingBuffer:true});r.setSize(W,H);r.toneMapping=T.ACESFilmicToneMapping;r.toneMappingExposure=1.25;
 const im=new Image();im.src="/telao-video.jpg";await im.decode();const v=new T.Texture(im);v.colorSpace=T.SRGBColorSpace;v.needsUpdate=true;
 const p=new WebGLPathTracer(r);p.textureSize.set(1920,1080);p.bounces=5;p.filterGlossyFactor=.8;p.minSamples=1;p.fadeDuration=0;p.renderDelay=0;p.dynamicLowRes=false;p.rasterizeScene=false;if(FINAL)p.tiles.set(2,2);
 const ns=(window.ARG||"1,2,3,4,5").split(","),f=document.createElement("canvas");f.width=W*(ns.length>1?2:1);f.height=H*Math.ceil(ns.length/2);const g=f.getContext("2d"),t0=performance.now(),gl=r.getContext(),px=new Uint8Array(4);
 for(const[i,n]of ns.entries()){const q=QUADROS[n],c=monta(q,v),[de,pa,an]=q.cam,k=new T.PerspectiveCamera(an,W/H,.1,300);k.position.set(...de);k.lookAt(...pa);c.updateMatrixWorld(true);k.updateMatrixWorld(true);
  p.setScene(c,k);while(p.samples<AM){p.renderSample();gl.readPixels(0,0,1,1,gl.RGBA,gl.UNSIGNED_BYTE,px);if(Math.floor(p.samples)%8===0)await new Promise(z=>setTimeout(z,0))}
  g.drawImage(r.domElement,(i%2)*W,Math.floor(i/2)*H)}
 window.info=Math.round(performance.now()-t0)+"ms";return f.toDataURL("image/png").split(",")[1]}
