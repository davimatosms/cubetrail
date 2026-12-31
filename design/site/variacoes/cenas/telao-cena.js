// A cena do telão, comandada por um número só: p, de 0 a 1, o quanto a pessoa rolou a seção.
// Nada depende de tempo nem do quadro anterior, então a prévia e o render final mostram o mesmo movimento.
import {T,ceu,mat,malha,sol,fbm,ruido,ss} from "./base.js";
import {personagem,quimono,palha,sabio} from "./personagens.js";
const PI=Math.PI,V3=(...a)=>new T.Vector3(...a),E=new T.SphereGeometry(1,40,28);
export const LT=8,AT=4.5,TOPO=5.9;
const PX=LT/2+.42,RX=-PX-.42,CORDA_X=-4.74,CORDA_Z=.10;
const neve=(x,z)=>.34*fbm(x*.09,z*.09,3)-.10*Math.exp(-(x*x+z*z)/90)+.5*ss(8,40,-z)*Math.max(0,fbm(x*.05,z*.05,2)+.3);
const mix=(a,b,t)=>a+(b-a)*t,lim=x=>Math.min(1,Math.max(0,x));

/** Curva suave pelos pontos [p, valor], sem parar em cada um. */
function trilha(ks,p){const n=ks.length-1;if(p<=ks[0][0])return[].concat(ks[0][1]);if(p>=ks[n][0])return[].concat(ks[n][1]);let i=0;while(p>ks[i+1][0])i++;
 const v=k=>[].concat(ks[k][1]),d=k=>{if(k<=0||k>=n)return v(k).map(()=>0);const a=v(k-1),b=v(k+1),h=ks[k+1][0]-ks[k-1][0];return a.map((x,j)=>(b[j]-x)/h)};
 const h=ks[i+1][0]-ks[i][0],t=(p-ks[i][0])/h,a=v(i),b=v(i+1),da=d(i),db=d(i+1),t2=t*t,t3=t2*t;return a.map((x,j)=>x*(2*t3-3*t2+1)+h*da[j]*(t3-2*t2+t)+b[j]*(3*t2-2*t3)+h*db[j]*(t3-t2))}

// ---- o roteiro
const PUXADAS=[{i:.36,f:.44,de:.03,ate:.26,peso:.55},{i:.44,f:.535,de:.26,ate:.58,peso:.78},{i:.535,f:.65,de:.58,ate:1,peso:1}];
const CAMERA=[[0,[-.9,1.7,20.5,0,4.25,0,33]],[.14,[-1.5,1.65,18.2,-.7,3.95,0,33]],[.33,[-6.7,1.5,10.9,-3.8,3.3,0,37]],[.45,[-6.0,1.4,11.8,-3.1,3.3,0,36]],[.65,[-3.9,1.45,14.2,-1.7,3.25,0,35]],[.76,[-2.4,1.8,15.2,-1.3,3.4,0,34]],[.86,[-.9,3.0,11.6,-.35,3.6,0,33.4]],[.97,[0,3.65,7.79,0,3.65,0,33]],[1,[0,3.65,7.79,0,3.65,0,33]]];
const CAMINHO=[[.11,[-2.3,3.6]],[.18,[-4.6,3.0]],[.245,[-6.5,.9]],[.28,[-6.25,-.55]]];
const GIRO=[[.095,PI-.35],[.13,4.35],[.19,4.05],[.25,3.55],[.285,5.2],[.32,2*PI+.72]];
/** 0 no alto da corda, 1 embaixo, com o corpo indo antes das mãos. */
function puxada(p,adianta=0){for(const q of PUXADAS){const t=(p+adianta-q.i)/(q.f-q.i);if(t<0)return{q,sobe:0,puxa:0};if(t<=1)return{q,sobe:ss(0,.36,t),puxa:ss(.36,.90,t)}}return{q:PUXADAS[2],sobe:1,puxa:1,fim:true}}
export function abertura(p){let a=PUXADAS[0].de;for(const q of PUXADAS)a+=(q.ate-q.de)*ss(.36,.92,(p-q.i)/(q.f-q.i));const d=p-.645;return d>0?a+.022*Math.exp(-d*60)*Math.sin(d*230):a}
export const luz=p=>{const a=ss(.685,.70,p)*.35,b=ss(.712,.745,p);return Math.max(a*(1-ss(.70,.708,p)*.7),b)};
function inclina(p){const b=puxada(p,.007),peso=b.q.peso,solta=b.fim?1-ss(.655,.685,p):1;const volta=b.fim?1:1-ss(0,.30,((p+.007)-b.q.i)/(b.q.f-b.q.i));
 // a puxada anterior ainda pesa enquanto ele sobe as mãos de novo
 const ant=PUXADAS[PUXADAS.indexOf(b.q)-1]?.peso??0,puxa=-.235*peso*b.puxa,resto=b.fim||b.puxa>0?0:-.235*ant*volta,estica=.07*b.sobe*(1-b.puxa)*(b.fim?0:1);
 return(puxa+resto)*solta+estica+.17*ss(.735,.775,p)*(1-ss(.81,.85,p))}
export const legenda=p=>p<.11?"Espera":p<.285?"Caminha até a corda":p<.36?"Ajeita o chapéu e segura a corda":p<.44?"Primeira puxada":p<.535?"Segunda puxada":p<.65?"Terceira puxada":p<.685?"O pano assenta":p<.735?"A tela acende":p<.83?"Reverência":p<.97?"A câmera entra no telão":"O vídeo toca";

// ---- o Mestre, com as juntas soltas
function braco(m){const g=new T.Group(),a=malha(E,m),b=malha(E,m),o=malha(E,m);g.add(a,b,o);const cima=V3(0,1,0);
 const seg=(x,p,q)=>{const d=q.clone().sub(p),n=d.length();x.position.copy(p).addScaledVector(d,.5);x.scale.set(.15,n/2+.09,.21);x.quaternion.setFromUnitVectors(cima,d.divideScalar(n||1))};
 g.leva=(ombro,mao,polo)=>{const d=mao.clone().sub(ombro),n=d.length(),L=Math.max(.80,n*.505),dir=d.clone().divideScalar(n),alt=Math.sqrt(Math.max(0,L*L-n*n/4)),k=polo.clone().addScaledVector(dir,-polo.dot(dir)).normalize(),c=ombro.clone().addScaledVector(dir,n/2).addScaledVector(k,alt);seg(a,ombro,c);seg(b,c,mao);o.position.copy(c);o.scale.set(.15,.15,.19)};return g}
function mestre(){
 const F=new T.Group(),K=new T.Group(),dentro={para:[.02,0,0],de:[0,0,0]};let barba,chapeu;
 const c=personagem("mestre",{s:[1.10,.94,1.08],fechado:[true,true],bracos:[dentro,dentro],veste:q=>{quimono(q,true);palha(q,{r:1.5,h:.70});chapeu=q.A.children.at(-1);const antes=q.G.children.length;sabio(q,{barba:.72,larga:1.15});
  // as quatro primeiras mechas são as sobrancelhas; o resto balança com atraso
  barba=new T.Group();barba.position.set(0,.24,1.02);for(const m of q.G.children.slice(antes+4)){m.position.sub(barba.position);barba.add(m)}q.G.add(barba)}},{folha:true});
 c.position.y=1.2;K.add(c);F.add(K);const eixo=chapeu.rotation.clone(),pele=mat("#6d7988",{roughness:.55}),bs=[-1,1].map(()=>{const b=braco(pele);K.add(b);return b});
 const pes=[-1,1].map(l=>{const g=new T.Group(),m=mat("#ff8a2b",{roughness:.38});for(const d of[-1,0,1])g.add(malha(E,m,[d*.12,.075,.60-Math.abs(d)*.05],[0,d*.25,0],[.10,.075,.27]));g.position.x=l*.44;F.add(g);return g});
 F.move=p=>{
  const pos=q=>trilha(CAMINHO,q),[x,z]=pos(p),[giro]=trilha(GIRO,p);let s=0,ax,az;for(let i=0;i<=40;i++){const[u,v]=pos(mix(.11,Math.min(p,.28),i/40));if(i&&p>.11)s+=Math.hypot(u-ax,v-az);ax=u;az=v}
  s+=Math.max(0,Math.min(p,.32)-.25)*9;const anda=ss(.11,.13,p)*(1-ss(.29,.32,p)),passo=.56,ciclo=s/(2*passo);
  F.position.set(x,neve(x,z)+.01,z);F.rotation.y=giro;
  pes.forEach((g,i)=>{const t=(ciclo+i*.5)%1,ar=t>.5?(t-.5)*2:0;g.position.z=anda*passo*(t<.5?.5-2*t:ar*ar*(3-2*ar)-.5);g.position.y=anda*.20*Math.sin(PI*ar);g.rotation.x=anda*.35*Math.sin(PI*ar)});
  const lean=inclina(p),bal=anda*.085*Math.sin(2*PI*ciclo+.8);K.rotation.set(lean+anda*.05,anda*.06*Math.cos(2*PI*ciclo),bal+(p>.36&&p<.68?-lean*.22:0));K.position.y=.035+anda*.05*Math.abs(Math.sin(2*PI*ciclo));
  const atraso=(lean-inclina(p-.010))*2.6+(lean-inclina(p-.022))*1.2;barba.rotation.set(Math.max(-.30,Math.min(.30,-atraso))+.10*anda*Math.sin(4*PI*ciclo),0,-bal*1.4);chapeu.rotation.set(eixo.x-atraso*.22,eixo.y,eixo.z-bal*.5);
  F.updateMatrixWorld(true);
  const b=puxada(p),alto=mix(b.q===PUXADAS[0]?2.0:1.36,2.42,b.sobe),yD=mix(alto,1.30,b.puxa),yE=mix(mix(b.q===PUXADAS[0]?1.0:.72,1.12,b.sobe),.66,b.puxa),pux=.14*b.puxa*b.q.peso;
  const noMundo=(...v)=>K.worldToLocal(V3(...v)),pega=ss(.325,.352,p)*(1-ss(.662,.70,p)),reza=ss(.71,.75,p),aj=ss(.288,.303,p)*(1-ss(.318,.332,p));
  for(const[i,l]of[-1,1].entries()){const ombro=V3(l*.99,1.42,.06),atras=V3(l*(1.02-anda*-.10),.80,mix(-.78,.10+l*.38*Math.sin(2*PI*ciclo),anda)),mao=atras.clone();
   if(i===0&&aj>0)mao.lerp(V3(-1.02,2.12,1.0),aj);
   if(pega>0)mao.lerp(noMundo(CORDA_X-pux,(i?yD:yE)+F.position.y,CORDA_Z+(i?-.03:.05)),pega);
   if(reza>0)mao.lerp(V3(l*.12,1.06,1.66),reza);
   const frente=Math.max(pega,reza,aj);bs[i].leva(ombro,mao,V3(l*1.0,mix(-.1,-.55,frente),mix(-.6,.35,frente)))}
  F.maos=pega>.98?[V3(CORDA_X-pux,yD+F.position.y,CORDA_Z),V3(CORDA_X-pux*.8,yE+F.position.y,CORDA_Z)]:null;F.pega=pega;F.pux=pux;F.yD=yD+F.position.y;F.yE=yE+F.position.y};
 return F}

// ---- o cenário
function serra(z,alto,cor,sem,leve){const g=new T.PlaneGeometry(190,34,leve?300:520,leve?64:110);g.rotateX(-PI/2);const V=g.attributes.position;for(let i=0;i<V.count;i++){const x=V.getX(i),d=V.getZ(i),e=Math.max(0,1-Math.abs(d)/17);let k=0,a=.55,f=.045;for(let o=0;o<6;o++){k+=a*(1-Math.abs(ruido(x*f+sem*9,d*f*1.3+sem,o*5.1))*1.9);a*=.48;f*=2.07}
 const vale=.42+.58*ss(4,46,Math.abs(x-6));V.setY(i,alto*Math.pow(e,.8)*Math.max(0,k)*vale-1.2)}g.computeVertexNormals();return malha(g,mat(cor,{roughness:.95}),[0,0,z])}
const brilho=(cor,forca)=>mat("#000",{emissive:cor,emissiveIntensity:forca,roughness:1});
const curva=(p,r)=>new T.TubeGeometry(new T.CatmullRomCurve3(p,false,"centripetal"),160,r,10);

export function criaCena(video,{leve=false}={}){
 const c=new T.Scene();c.background=ceu("#02040f","#3d4d96",.42);if(!leve)c.environment=ceu("#18265e","#5a6bb0",.55);
 const lua=sol("#b4caff",1.9,[-13,10,3]);c.add(lua);const add=(...o)=>{const m=malha(...o);c.add(m);return m};
 const g=new T.PlaneGeometry(150,110,leve?260:420,leve?190:320);g.rotateX(-PI/2);const V=g.attributes.position;for(let i=0;i<V.count;i++)V.setY(i,neve(V.getX(i),V.getZ(i)));g.computeVertexNormals();add(g,mat("#e8edff",{roughness:.82}));
 c.add(serra(-74,30,"#5a69a8",1.7,leve),serra(-50,15,"#46548f",4.3,leve));
 for(let i=0;i<150;i++){const a=ruido(i*1.37,2.2)*2.6,b=.10+.62*Math.abs(ruido(i*2.11,7.7))*1.7,R=120;add(new T.SphereGeometry(.09+.13*Math.abs(ruido(i*.7,4.4)),6,5),brilho("#cfdcff",.9),[Math.sin(a)*Math.cos(b)*R,Math.sin(b)*R,-Math.cos(a)*Math.cos(b)*R])}
 const md=mat("#8a5a3a",{roughness:.55}),ver=mat("#b8304f",{roughness:.5}),our=mat("#e8b64a",{roughness:.25,metalness:leve?.2:.85}),ferro=mat("#3a2418");
 for(const l of[-1,1]){const b=neve(l*PX,0)-.3;add(new T.CylinderGeometry(.13,.17,TOPO+.55-b,28),md,[l*PX,(TOPO+.55+b)/2,0]);add(new T.SphereGeometry(.19,28,20),our,[l*PX,TOPO+.62,0]);add(new T.SphereGeometry(.62,40,24),mat("#e8edff",{roughness:.85}),[l*PX,b+.22,.05],[0,0,0],[1.25,.42,1]);add(new T.CylinderGeometry(.39,.39,.10,48),ver,[l*(LT/2+.2),TOPO+.12,0],[0,0,PI/2])}
 add(new T.CylinderGeometry(.075,.075,LT+1.5,24),md,[0,TOPO+.12,0],[0,0,PI/2]);const rolo=add(new T.CylinderGeometry(1,1,LT+.35,48),mat("#efeaf8",{roughness:.8}),[0,TOPO+.12,0],[0,0,PI/2]);
 const roda=new T.Group();roda.add(malha(new T.TorusGeometry(.23,.075,18,48),our),malha(new T.CylinderGeometry(.19,.19,.10,32),md,[0,0,0],[PI/2,0,0]));for(let i=0;i<3;i++)roda.add(malha(new T.BoxGeometry(.34,.035,.12),our,[0,0,0],[0,0,i*PI/3]));roda.position.set(RX,TOPO+.12,.06);c.add(roda);
 const lx=-PX,lz=.62,ly=3.75,quente=new T.PointLight("#ffae62",30,0,2);quente.position.set(lx-.55,ly-.2,lz+1.1);c.add(quente);
 add(new T.SphereGeometry(.24,36,24),brilho("#ffb469",3.2),[lx,ly,lz],[0,0,0],[1,1.18,1]);for(const y of[-.29,.29])add(new T.CylinderGeometry(.13,.13,.06,28),ferro,[lx,ly+y,lz]);add(curva([V3(lx,ly+.95,.05),V3(lx,ly+.98,.4),V3(lx,ly+.9,lz),V3(lx,ly+.3,lz)],.022),ferro);
 const focos=[-3,0,3].map(x=>{const e=new T.SpotLight("#a9c6ff",0,0,1.25,1,2);e.position.set(x,3.4,.5);e.target.position.set(x*1.35,-.6,6);c.add(e,e.target);return e});
 // o pano só ondula no meio: a barra de madeira embaixo é reta
 const pg=new T.PlaneGeometry(1,1,leve?70:140,leve?44:90),base=pg.attributes.position.array.slice(),panoM=mat("#f1edfb",{roughness:.88,side:T.DoubleSide,emissive:"#ffffff",emissiveMap:video,emissiveIntensity:0}),pano=add(pg,panoM),barra=add(new T.CapsuleGeometry(.085,LT+.2,8,24),ver,[0,0,0],[0,0,PI/2]);
 const cordaM=mat("#d9b77c",{roughness:.9}),corda=add(new T.BufferGeometry(),cordaM),M=mestre();c.add(M);
 function atualiza(p){
  const a=abertura(p),L=luz(p),h=Math.max(.05,AT*a),rr=.30-.13*Math.min(1,a);
  c.environmentIntensity=mix(.62,.34,L);c.backgroundIntensity=mix(.9,.7,L);lua.intensity=mix(1.9,.75,L);quente.intensity=mix(30,26,L);for(const f of focos)f.intensity=70*L;panoM.emissiveIntensity=1.05*L;panoM.color.set("#f1edfb").multiplyScalar(1-L);
  rolo.scale.set(rr,1,rr);
  const v=q=>(abertura(q)-abertura(q-.004))/.004;let f=0;for(let i=0;i<6;i++)f+=v(p-i*.005)/6;const vento=Math.min(1,Math.max(0,f)/7),d=Math.max(0,p-.645),resto=.5*Math.exp(-d*45)*ss(.40,.65,p),pend=.30*vento-.16*(v(p)-v(p-.02))/14+.16*Math.exp(-d*38)*Math.sin(d*150)*(d>0?1:0),amp=(.05+.95*Math.max(vento,resto))*(1-ss(.655,.70,p))*Math.min(1,h/1.2);
  const Q=pg.attributes.position,z0=.02+rr;for(let i=0;i<Q.count;i++){const X=base[i*3]*LT,t=.5-base[i*3+1],me=Math.sin(PI*Math.min(1,t*1.02));Q.setXYZ(i,X,TOPO-t*h,z0+pend*t*t+amp*me*(.16*Math.sin(X*.9+1.1+p*38)+.07*Math.sin(X*2.3-t*5+p*70)))}Q.needsUpdate=true;pg.computeVertexNormals();
  barra.position.set(0,TOPO-h,z0+pend);roda.rotation.z=a*AT/.27;
  M.move(p);
  const ini=V3(RX-.27,TOPO+.10,.06),pts=[V3(RX+.05,TOPO+.38,.06),V3(RX-.17,TOPO+.32,.06),ini],k=M.pega,sol1=[5,3.9,2.8,1.7].map(y=>V3(RX-.25+.02*Math.sin(p*90+y),y,.08)),sobra=a*.9;
  const A=V3(CORDA_X-M.pux,M.yD,CORDA_Z),B=V3(CORDA_X-M.pux*.8,M.yE,CORDA_Z),pres=[ini.clone().lerp(A,.4),ini.clone().lerp(A,.75),A,B];sol1.forEach((q,i)=>pts.push(q.lerp(pres[i],k)));
  const chao=V3(CORDA_X+.10,neve(CORDA_X,.3)+.07,.32);pts.push(V3(CORDA_X+.02,mix(1.0,.55,k),.14).lerp(chao,.15),chao);for(let i=1;i<=6;i++){const an=i*1.15+2.2,r=.16+.05*i*(.35+sobra);pts.push(V3(chao.x+.22+Math.cos(an)*r,chao.y+.012*i,chao.z+.28+Math.sin(an)*r))}
  corda.geometry.dispose();corda.geometry=curva(pts,.05);
  c.updateMatrixWorld(true)}
 return{cena:c,atualiza,lua}}

/** Tela mais estreita que 16:9 abre o ângulo, para o telão caber na largura. Tela mais larga termina com o vídeo cobrindo tudo. */
export function poeCamera(k,p,prop=16/9){const[x,y,z,a,b,d,an]=trilha(CAMERA,p);k.position.set(x,y,z);k.lookAt(a,b,d);k.aspect=prop;const f=Math.tan(an*PI/360);
 const abre=prop<16/9?f*(16/9)/prop:mix(f,f*(16/9)/prop,ss(.80,.97,p));k.fov=Math.atan(abre)*360/PI;k.updateProjectionMatrix()}
