// Cordilheira da abertura: silhueta do mockup B, esculpida por erosão de gotas. ARG: montanha | neve | (vazio = tudo)
import {T,ceu,tira,mat,terreno,crista,fbm,sol} from "./base.js";
const c=new T.Scene();c.environment=ceu("#1c56cf","#ffd9bf",.62);c.background=window.ARG?null:ceu("#2f4fe0","#ffb59c",.62);c.environmentIntensity=.95;c.add(sol("#ffae78",6,[-14,7,7]));
const X0=-80,Z0=-78,LX=160,LZ=84,GX=1280,GZ=672,D=LX/(GX-1);
const base=(x,z)=>{const u=x+fbm(x*.11,z*.11,3,1.7)*3,v=z+fbm(x*.11,z*.11,3,8.2)*3;const cone=(a,b,R)=>Math.pow(Math.max(0,1-Math.hypot(x-a+fbm(x*.07,z*.07,3)*9,z-b)/R),1.25);const e=Math.max(cone(3,-44,40),cone(-31,-56,34)*.72,cone(38,-60,36)*.7);return -5+e*13.5+crista(u*.055+1.3,v*.055+2,8)*(2.5+9.5*Math.min(1,e*1.6))};
const h=new Float32Array(GX*GZ);for(let j=0;j<GZ;j++)for(let i=0;i<GX;i++)h[j*GX+i]=base(X0+i*D,Z0+j*D)/D;
let semente=7;const rnd=()=>(semente=(semente*16807)%2147483647)/2147483647;
const amo=(x,y)=>{const i=x|0,j=y|0,u=x-i,v=y-j,q=j*GX+i,a=h[q],b=h[q+1],d=h[q+GX],e=h[q+GX+1];return[(b-a)*(1-v)+(e-d)*v,(d-a)*(1-u)+(e-b)*u,a*(1-u)*(1-v)+b*u*(1-v)+d*(1-u)*v+e*u*v]};
const pincel=[];for(let j=-2;j<=2;j++)for(let i=-2;i<=2;i++){const w=Math.max(0,2.5-Math.hypot(i,j));if(w)pincel.push([i,j,w])}const somaP=pincel.reduce((s,p)=>s+p[2],0);
for(let n=0;n<260000;n++){let x=3+rnd()*(GX-8),y=3+rnd()*(GZ-8),dx=0,dy=0,vel=1,agua=1,sed=0;for(let k=0;k<48;k++){const i=x|0,j=y|0,u=x-i,v=y-j,[gx,gy,a]=amo(x,y);dx=dx*.08-gx*.92;dy=dy*.08-gy*.92;const l=Math.hypot(dx,dy);if(l<1e-6)break;dx/=l;dy/=l;x+=dx;y+=dy;if(x<3||y<3||x>GX-5||y>GZ-5)break;const dh=amo(x,y)[2]-a,cap=Math.max(-dh,.01)*vel*agua*4,q=j*GX+i;
 if(sed>cap||dh>0){const m=dh>0?Math.min(dh,sed):(sed-cap)*.3;sed-=m;h[q]+=m*(1-u)*(1-v);h[q+1]+=m*u*(1-v);h[q+GX]+=m*(1-u)*v;h[q+GX+1]+=m*u*v}else{const m=Math.min((cap-sed)*.3,-dh);for(const[a,b,w]of pincel)h[q+b*GX+a]-=m*w/somaP;sed+=m}
 vel=Math.sqrt(Math.max(0,vel*vel-dh*1.6));agua*=.98}}
// Encostas não passam de TALUDE (sem paredões esticados) e a neve dos vales fica lisa.
const TALUDE=1.8;for(let n=0;n<70;n++)for(let j=1;j<GZ-1;j++)for(let i=1;i<GX-1;i++){const q=j*GX+i;for(const o of[1,-1,GX,-GX]){const d=h[q]-h[q+o]-TALUDE;if(d>0){h[q]-=d*.22;h[q+o]+=d*.22}}}
for(let n=0;n<5;n++){const a=h.slice();for(let j=1;j<GZ-1;j++)for(let i=1;i<GX-1;i++){const q=j*GX+i,m=(a[q-1]+a[q+1]+a[q-GX]+a[q+GX])/4,g=Math.hypot(a[q+1]-a[q-1],a[q+GX]-a[q-GX])/2;h[q]=a[q]+(m-a[q])*.8*Math.max(0,1-g/1.1)}}
const cub=(a,b,d,e,t)=>b+.5*t*(d-a+t*(2*a-5*b+4*d-e+t*(3*(b-d)+e-a)));
const alt=(x,z)=>{const X=Math.min(GX-3.01,Math.max(1,(x-X0)/D)),Y=Math.min(GZ-3.01,Math.max(1,(z-Z0)/D)),i=X|0,j=Y|0,u=X-i,l=o=>{const q=(j+o)*GX+i;return cub(h[q-1],h[q],h[q+1],h[q+2],u)};return cub(l(-1),l(0),l(1),l(2),Y-j)*D};
if(window.ARG!=='neve'){const NX=2300,NZ=1250,g=new T.PlaneGeometry(LX-2,LZ-2,NX,NZ);g.rotateX(-Math.PI/2);g.translate(X0+LX/2,0,Z0+LZ/2);const P=g.attributes.position;for(let i=0;i<P.count;i++)P.setY(i,alt(P.getX(i),P.getZ(i)));g.computeVertexNormals();
 const liso=g.attributes.normal.clone();{const M=g.attributes.normal;for(let i=0;i<P.count;i++){const x=P.getX(i),y=P.getY(i),z=P.getZ(i),r=Math.min(1,Math.max(0,(.8-M.getY(i))*4)),d=((crista(x*.62+z*.3,y*.22+z*.3,5,2.2)-.55)*.3)*r;P.setXYZ(i,x+M.getX(i)*d,y+M.getY(i)*d,z+M.getZ(i)*d)}g.computeVertexNormals()}
 const K=g.attributes.normal,q=new Float32Array(P.count*4),t=new T.Color(),neve=new T.Color("#fdfbff"),r1=new T.Color("#4a4f86"),r2=new T.Color("#6f6fa3"),r=new T.Color();for(let i=0;i<P.count;i++){const x=P.getX(i),y=P.getY(i),z=P.getZ(i);let e=(.50-(liso.getY(i)*.72+K.getY(i)*.28)+fbm(x*.3+z*.2,y*.28,4,z*.25)*.2)*13;e=Math.min(1,Math.max(0,e));r.copy(r1).lerp(r2,Math.min(1,Math.max(0,.5+fbm(x*.4,y*1.6,4,z*.4)*1.8)));t.copy(neve).lerp(r,e*e*(3-2*e));q.set([t.r,t.g,t.b,1],i*4)}g.setAttribute("color",new T.BufferAttribute(q,4));c.add(new T.Mesh(g,mat("#ffffff",{roughness:.95,vertexColors:true})))}
const nv=(x,z)=>.2+fbm(x*.16+5,z*.16,4)*.7+fbm(x*1.2,z*1.2,3)*.08-Math.max(0,3-z)*.32;const f=terreno(60,560,(x,z)=>nv(x,z+9),t=>t.set("#f4f6ff"));f.position.set(0,0,9);if(window.ARG!=='montanha')c.add(f);
const W=3900,H=1300,k=new T.PerspectiveCamera(28.5,W/H,.1,400);k.position.set(0,2.6,16);k.lookAt(0,2.75,0);
export default()=>tira(c,k,W,H,120);
