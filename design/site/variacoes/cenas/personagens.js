// Os pinguins com personalidade. PERSONAGENS é a direção escolhida, "Expedição"; DIRECAO guarda as três do estudo.
// modo: {folha: sem pés e centrado na origem, passo: -1 a 1, frio, pisca, golpe}
import {T,RoundedBoxGeometry,pinguim,forma,pintura,ss,mat,malha,cachecol,mochila} from "./base.js";
const E=new T.SphereGeometry(1,48,32),PI=Math.PI;
const COR={arquiteto:["#6a55f2","#4a34cf"],coder:["#2f8bff","#1559e0"],revisor:["#25bfa3","#0c8c7b"],devops:["#ff7fb0","#e0478c"],mestre:["#8794a3","#64707f"],guia:["#4b66ff","#2a3de0"],prancha:["#f2604c","#c23a2e"],sanfona:["#f0c33c","#cf9a1c"],peixes:["#454d66","#2a3044"]};
const larg=y=>1+.13*ss(.35,-.75,y)-.05*ss(.2,.95,y);
const frente=(x,Y)=>{const y=Y/1.24,w=larg(y);return Math.sqrt(Math.max(0,1-y*y-(x/w)**2))*w*.96};
const cap=(r,l)=>new T.CapsuleGeometry(r,l,10,20);
const casca=(de,ate,f=1)=>{const g=new T.SphereGeometry(1,120,70,0,PI*2,de*PI,(ate-de)*PI),P=g.attributes.position,v=new T.Vector3();for(let i=0;i<P.count;i++){v.fromBufferAttribute(P,i);v.copy(forma(v));P.setXYZ(i,v.x*f,v.y,v.z*f)}g.computeVertexNormals();return g};
const tubo=(pts,r)=>new T.TubeGeometry(new T.CatmullRomCurve3(pts.map(p=>new T.Vector3(...p))),60,r,14);

function personagem(ag,{s=[1,1,1],olho=1,palpebra=[0,0],inclPalp=0,fechado=[false,false],olhar=[0,0],sobr=null,bico=0,bicoX=0,bracos=[{},{}],gordo=1,pe=[0,0],veste}={},modo={}){
 if(modo.pisca)fechado=[true,true];
 const F=new T.Group(),G=new T.Group(),A=new T.Group(),[c1,c2]=COR[ag];A.scale.set(...s);
 const esc=mat(c2,{roughness:.55,sheen:.4,sheenRoughness:.5,sheenColor:new T.Color(c1)}),pele=mat(c1,{roughness:.5});
 const preto=mat("#0b0d1a",{roughness:.12,clearcoat:1,clearcoatRoughness:.05}),luz=mat("#ffffff",{roughness:.3,emissive:"#ffffff",emissiveIntensity:.5}),lar=mat("#ff8a2b",{roughness:.38}),lar2=mat("#f06a14",{roughness:.45});
 const P=(x,y,d=0)=>[x*s[0],y*s[1],frente(x,y)*s[2]+d],p=(m,...r)=>G.add(malha(m,...r));
 p(casca(0,1),mat("#ffffff",{map:pintura(c1),roughness:.5,sheen:.35,sheenRoughness:.5,sheenColor:new T.Color("#ffffff")}),[0,0,0],[0,0,0],s);
 [-1,1].forEach((l,i)=>{
  const c=P(l*.27,.50,.012),R=[-.25,l*.3,0];
  if(fechado[i])p(new T.TorusGeometry(.12*olho,.024,12,30,PI),preto,[c[0],c[1]-.05,c[2]+.03],[-.2,l*.3,0]);
  else{c[0]+=olhar[0]*.06;c[1]+=olhar[1]*.05;p(E,preto,c,R,[.105*olho,.155*olho,.06]);p(E,luz,[c[0]+.035*olho+olhar[0]*.02,c[1]+.06*olho+olhar[1]*.02,c[2]+.058],[0,0,0],[.034*olho,.042*olho,.014]);p(E,luz,[c[0]-.035*olho,c[1]-.06*olho,c[2]+.057],[0,0,0],[.015,.018,.008]);
   if(palpebra[i]>0)p(new T.SphereGeometry(1,40,24,0,PI*2,0,Math.acos(1-2*palpebra[i])),pele,c,[-.25,l*.3,l*inclPalp],[.125*olho,.172*olho,.082])}
  if(sobr){const b=P(l*.29,(sobr.y??.74)+(sobr.dy?.[i]??0),.03);p(cap(sobr.r??.036,sobr.l??.17),sobr.m??mat(c2,{roughness:.6}),b,[-.45,l*.3,PI/2+l*(sobr.a?.[i]??0)])}
  p(E,mat("#ff9db5",{roughness:.8}),P(l*.50,.27,-.01),[-.1,l*.62,0],[.095,.058,.014]);
  // braço: do ombro à mão, passando pelo cotovelo quando houver
  const livre=!bracos[i].para,b=!livre?bracos[i]:modo.frio?{de:[l*.93,.1,.25],via:[l*1.05,-.25,.72],para:[l*.5,-.18,1.14]}:{para:[l*1.20,-.55,.16+l*(modo.passo??0)*.42]},o=[l*.90,.26,.05],pts=[b.de??o,...(b.via?[b.via]:[]),b.para??[l*1.20,-.55,.16]].map((q,k)=>new T.Vector3(q[0]*s[0],q[1]*s[1],q[2]*s[2]));
  for(let k=1;k<pts.length;k++){const d=pts[k].clone().sub(pts[k-1]),n=d.length(),x=malha(E,esc,pts[k-1].clone().addScaledVector(d,.5).toArray(),[0,0,0],[.145*gordo,n/2+.09,.215*gordo]);x.quaternion.setFromUnitVectors(new T.Vector3(0,1,0),d.normalize());G.add(x)}
  if(!modo.folha)for(const d of[-1,0,1])p(E,lar,[(l*.40)*s[0]+d*.12,-1.20*s[1]+pe[i],.62*s[2]-Math.abs(d)*.05+pe[i]*1.1],[pe[i]?-.5:0,d*.25,0],[.10,.075,.27]);
 });
 const m=P(bicoX*.05,.335,.05);p(E,lar,m,[.12,0,bicoX*.12],[.15,.075,.17]);
 if(bico>0)p(E,mat("#7a1f33",{roughness:.6}),[m[0],m[1]-.05-bico*.05,m[2]-.05],[.3,0,0],[.10,.05+bico*.07,.10]);
 p(E,lar2,[m[0]+bicoX*.02,m[1]-.06-bico*.13,m[2]-.035],[.25+bico*.35,0,bicoX*.22],[.105,.042,.13]);
 G.add(A);veste?.({G,A,P,p,s,esc,modo});F.add(G);if(!modo.folha)G.position.y=1.275*s[1];return F}

// ---------- roupas e objetos ----------
const lã=c=>mat(c,{roughness:.85,sheen:.8,sheenColor:new T.Color("#ffffff").lerp(new T.Color(c),.5)});
const boina=({A})=>{const m=mat("#15161f",{roughness:.75,sheen:.6,sheenColor:new T.Color("#555a80")}),b=new T.Group();b.add(malha(E,m,[0,0,0],[0,0,0],[.80,.21,.78]),malha(new T.TorusGeometry(.56,.075,20,60),m,[-.05,-.13,0],[PI/2,0,0]),malha(cap(.035,.12),m,[.02,.25,0],[0,0,-.3]));b.position.set(.08,1.15,-.02);b.rotation.set(-.12,0,-.16);A.add(b)};
const fones=({A},k=1)=>{const m=mat("#12131c",{roughness:.35,clearcoat:.8,clearcoatRoughness:.15}),pt=[];for(let i=0;i<=30;i++){const t=PI*i/30;pt.push([Math.cos(t)*1.07,.42+Math.sin(t)*.98,0])}A.add(malha(tubo(pt,.065*k),m));for(const l of[-1,1])A.add(malha(new T.CylinderGeometry(.27*k,.27*k,.17*k,48),m,[l*1.05,.40,0],[0,0,PI/2]),malha(new T.CylinderGeometry(.14*k,.14*k,.03,40),mat("#5cc4ff",{emissive:"#2f9bff",emissiveIntensity:.8}),[l*(1.05+.095*k),.40,0],[0,0,PI/2]))};
const topete=({p,s,esc},n=3,h=.2)=>{for(let i=0;i<n;i++){const a=(i-(n-1)/2)*.42;p(cap(.05,h),esc,[Math.sin(a)*.22*s[0],1.24*s[1]+h*.42-Math.abs(a)*.08,.05],[.15,0,-a*1.3])}};
const oculos=({G,P},{y=.5,r=.235}={})=>{const m=mat("#10121a",{roughness:.2});for(const l of[-1,1]){const c=P(l*.275,y,.085);G.add(malha(new T.TorusGeometry(r,.034,20,64),m,c,[-.14,l*.2,0]),malha(tubo([[c[0]+l*r*.95,c[1],c[2]-.03],P(l*.74,y+.04,.04),P(l*.9,y+.05,0)],.024),m))}const a=P(0,y+.03,.05);G.add(malha(cap(.028,.07),m,a,[0,0,PI/2]))};
const capacete=({A},luz)=>{const m=mat("#ffc22e",{roughness:.3,clearcoat:.8,clearcoatRoughness:.1}),b=new T.Group();b.add(malha(new T.SphereGeometry(.80,64,40,0,PI*2,0,PI/2),m,[0,0,0],[0,0,0],[1,.86,1]),malha(new T.CylinderGeometry(.92,.94,.07,72),m,[0,0,.05]));for(const d of[-.22,0,.22])b.add(malha(new T.TorusGeometry(.72,.055,16,60,PI),m,[d,0,0],[0,PI/2,0],[1,.93,1]));if(luz)b.add(malha(new T.CylinderGeometry(.17,.14,.16,40),mat("#2b2d3d",{roughness:.5}),[0,.28,.80],[PI/2-.1,0,0]),malha(new T.CylinderGeometry(.13,.13,.03,40),mat("#fff6cf",{emissive:"#ffe9a0",emissiveIntensity:2.2}),[0,.29,.89],[PI/2-.1,0,0]));b.position.set(0,.98,-.03);b.rotation.x=-.12;A.add(b)};
const quimono=({A,G,P,p,s},velho)=>{const m=mat("#8a2340",{roughness:.85,sheen:.5,sheenColor:new T.Color("#d06a80"),side:T.DoubleSide}),g=mat("#f3e3c4",{roughness:.85}),f=mat("#2b2138",{roughness:.8});
 A.add(malha(casca(.505,.93,1.045),m));for(const l of[1,-1])G.add(malha(tubo([P(l*.74,.02,.06),P(l*.42,-.18,.075),P(l*.1,-.42,.085),P(-l*.12,-.60,.09)],.062),g));
 A.add(malha(new T.TorusGeometry(1.03,.075,16,90),f,[0,-.62,0],[PI/2,0,0],[1,.965,1.5]));const n=P(.0,-.62,.17);p(E,f,n,[0,0,0],[.13,.11,.08]);for(const l of[-1,1])p(cap(.055,.26),f,[n[0]+l*.10,n[1]-.23,n[2]+.01],[-.12,0,l*.35]);
 // sobrancelhas enormes e penas brancas no alto
 if(velho)return;const b=mat("#6b3a1c",{roughness:.95});for(const l of[-1,1])for(let i=0;i<5;i++){const c=P(l*(.15+i*.10),.76+i*.012-i*i*.012,.07);p(cap(.066-i*.006,.13+i*.05),b,c,[-.35,l*.3,l*(1.0+i*.2)])}for(const a of[-.5,0,.5])p(cap(.05,.13),b,[a*.22,1.27*s[1],0],[0,0,-a*1.3])};
const cajado=(h=2.9)=>{const b=new T.Group();b.add(malha(tubo([[0,0,0],[.04,h*.35,0],[-.03,h*.7,0],[0,h,0]],.055),mat("#7a4a2a",{roughness:.85})));const g=mat("#a9e2ff",{roughness:.08,clearcoat:1,emissive:"#4fb8ff",emissiveIntensity:.35});b.add(malha(new T.OctahedronGeometry(.25),g,[0,h+.22,0],[0,.4,0],[.8,1.35,.8]),malha(new T.OctahedronGeometry(.14),g,[.17,h+.03,.05],[0,.2,-.6],[.7,1.3,.7]),malha(new T.OctahedronGeometry(.12),g,[-.15,h+.02,.05],[0,.2,.6],[.7,1.3,.7]));return b};
const em=(G,o,pos,rot=[0,0,0])=>{o.position.set(...pos);o.rotation.set(...rot);G.add(o)};
const tela=(w,h,f)=>{const c=document.createElement("canvas");c.width=w;c.height=h;f(c.getContext("2d"),w,h);const t=new T.CanvasTexture(c);t.colorSpace=T.SRGBColorSpace;return t};
const mapa=({G})=>{const b=new T.Group(),t=tela(900,560,(g,w,h)=>{g.fillStyle="#fbeed0";g.fillRect(0,0,w,h);g.lineWidth=5;g.strokeStyle="#d9c08c";for(let i=0;i<7;i++){g.beginPath();g.ellipse(620,220,40+i*48,24+i*36,.3,0,7);g.stroke()}g.strokeStyle="#6a55f2";g.lineWidth=13;g.setLineDash([30,22]);g.beginPath();g.moveTo(90,470);g.bezierCurveTo(260,300,330,520,470,350);g.lineTo(620,220);g.stroke();g.setLineDash([]);g.fillStyle="#ff5a4e";g.beginPath();g.arc(620,220,26,0,7);g.fill()});
 b.add(malha(new RoundedBoxGeometry(1.5,.94,.03,4,.012),mat("#fbeed0",{roughness:.9})),malha(new T.PlaneGeometry(1.46,.90),mat("#ffffff",{map:t,roughness:.9}),[0,0,.018]));for(const l of[-1,1])b.add(malha(cap(.065,.92),mat("#f0dcb0",{roughness:.9}),[l*.78,0,.03]));em(G,b,[0,-.52,1.36],[-.28,0,-.04])};
const notebook=({G,modo})=>{const b=new T.Group(),m=mat("#c9cfdf",{roughness:.3,metalness:.35});b.add(malha(new RoundedBoxGeometry(1.15,.05,.74,6,.025),m),malha(new RoundedBoxGeometry(1.15,.76,.045,6,.022),m,[0,.38,.40],[.16,0,0]),malha(new T.OctahedronGeometry(.1),mat("#5cc4ff",{emissive:"#2f9bff",emissiveIntensity:.8}),[0,.40,.435],[.16,.78,0],[1,1,.2]));if(modo.folha)b.scale.setScalar(.86);em(G,b,[0,modo.folha?-.52:-.62,modo.folha?1.14:1.32],[.12,0,0])};
const gorro=({A,p},c="#ff8f3f")=>{A.add(malha(casca(0,.27,1.05),lã(c),[0,.05,0]),malha(new T.TorusGeometry(.775,.115,20,80),lã("#fff1dc"),[0,.80,0],[PI/2,0,0]),malha(E,lã("#fff1dc"),[0,1.40,0],[0,0,0],[.19,.19,.19]))};
const lupa=()=>{const b=new T.Group();b.add(malha(new T.TorusGeometry(.33,.048,20,70),mat("#c98d2e",{roughness:.25,metalness:.6})),malha(cap(.052,.42),mat("#5a3320",{roughness:.6}),[.36,-.44,0],[0,0,.68]));return b};
const cinto=({A,P,p,s})=>{A.add(malha(new T.TorusGeometry(1.0,.06,16,90),mat("#7a4a2a",{roughness:.7}),[0,-.58,0],[PI/2,0,0],[1,.965,1.7]));p(new RoundedBoxGeometry(.26,.24,.07,6,.03),mat("#f0c040",{roughness:.25,metalness:.6}),P(0,-.58,.10));for(const l of[-1,1])p(new RoundedBoxGeometry(.3,.36,.16,6,.05),mat("#93592f",{roughness:.75}),P(l*.55,-.70,.10),[0,l*.55,0])};
const caixa=()=>{const b=new T.Group(),m=mat("#e8453c",{roughness:.35,clearcoat:.6});b.add(malha(new RoundedBoxGeometry(.95,.46,.46,8,.05),m,[0,-.40,0]),malha(new RoundedBoxGeometry(.98,.08,.49,6,.03),mat("#b52c28",{roughness:.4}),[0,-.22,0]),malha(new T.TorusGeometry(.2,.035,12,40,PI),mat("#2b2d3d",{roughness:.4}),[0,-.18,0]),malha(new RoundedBoxGeometry(.14,.12,.04,4,.015),mat("#f0c040",{metalness:.5,roughness:.3}),[0,-.26,.24]));return b};

const L=(x,y,z)=>[-x,y,z];
// Mestre: chapéu de palha, sobrancelhas e barba brancas. mecha é um tubo que afina até a ponta.
const pelo=()=>mat("#f7f4ee",{roughness:.75,sheen:.6,sheenColor:new T.Color("#ffffff")});
const mecha=(pts,r,ponta=.12,ach=1)=>{const n=40,k=16,c=new T.CatmullRomCurve3(pts.map(q=>new T.Vector3(...q))),g=new T.TubeGeometry(c,n,1,k),V=g.attributes.position,o=new T.Vector3(),v=new T.Vector3();for(let i=0;i<=n;i++){const t=i/n;c.getPointAt(t,o);const f=r*(ponta+(1-ponta)*Math.pow(Math.sin(Math.PI*Math.min(1,.28+t*.72)),.8));for(let j=0;j<=k;j++){const q=i*(k+1)+j;v.fromBufferAttribute(V,q).sub(o).multiplyScalar(f);v.z*=ach;v.add(o);V.setXYZ(q,v.x,v.y,v.z)}}g.computeVertexNormals();const G=new T.Group(),m=pelo();G.add(new T.Mesh(g,m));for(const t of[0,1]){c.getPointAt(t,o);const f=r*(ponta+(1-ponta)*Math.pow(Math.sin(Math.PI*Math.min(1,.28+t*.72)),.8));G.add(malha(E,m,o.toArray(),[0,0,0],[f,f,f*ach]))}return G};
const palha=({A},{r=1.40,h=.80,y=.90,inc=-.20}={})=>{const m=mat("#e9c98a",{roughness:.85,side:T.DoubleSide}),d=mat("#c99a55",{roughness:.85}),b=new T.Group();b.add(malha(new T.ConeGeometry(r,h,90,1,true),m,[0,h/2,0]));for(let i=0;i<=6;i++){const t=i/7;b.add(malha(new T.TorusGeometry(r*(1-t),i?.012:.035,12,90),d,[0,h*t,0],[PI/2,0,0]))}b.add(malha(E,d,[0,h-.01,0],[0,0,0],[.07,.05,.07]));b.position.set(0,y,-.02);b.rotation.set(inc,0,.06);A.add(b)};
const sabio=({G,P},{barba=1,larga=1}={})=>{for(const l of[-1,1]){
  G.add(mecha([P(l*.10,.76,.06),P(l*.30,.88,.10),P(l*.55,.80,.16),P(l*.74,.56,.24)],.105,.12));
  G.add(mecha([P(l*.22,.78,.07),P(l*.42,.80,.12),P(l*.60,.66,.18),P(l*.70,.42,.24)],.075,.12))}
 const z=(x,y,d)=>[x,y,frente(x,Math.max(y,-.55))+d];
 for(const[x,w,f]of[[0,.19,1],[-.16,.14,.82],[.16,.14,.82],[-.30,.10,.55],[.30,.10,.55]])G.add(mecha([z(x*.5*larga,.20,.03),z(x*1.1*larga,-.10,.17),z(x*.85*larga,-.06-.42*barba*f,.26),z(x*.3*larga+.05,-.16-.80*barba*f,.34)],w*larga,.06,.62));
 for(const l of[-1,1])G.add(mecha([z(l*.03,.235,.12),z(l*.22,.19,.13),z(l*.40,.02,.15),z(l*.46,-.16,.20)],.068,.10))};
const peixe=(c,k)=>{const b=new T.Group(),m=mat(c,{roughness:.3,clearcoat:.7});b.add(malha(E,m,[0,0,0],[0,0,0],[.52,.17,.2]),malha(new T.ConeGeometry(.2,.32,28),m,[-.60,0,0],[0,0,-PI/2],[1,1,.35]),malha(E,mat("#ffffff"),[.33,.05,.14],[0,0,0],[.055,.055,.04]),malha(E,mat("#10121a",{roughness:.1}),[.345,.05,.172],[0,0,0],[.03,.03,.02]));b.scale.setScalar(k);return b};
const prancha=()=>{const b=new T.Group();b.add(malha(new T.CapsuleGeometry(.34,1.75,12,40),mat("#3dd6c0",{roughness:.25,clearcoat:.9}),[0,0,0],[0,0,0],[1,1,.12]));for(const[y,c]of[[.45,"#fff1dc"],[.18,"#ffb52e"],[-.55,"#fff1dc"]])b.add(malha(new RoundedBoxGeometry(.66,.15,.10,4,.03),mat(c,{roughness:.4}),[0,y,0]));return b};
const goggles=({A,P,p})=>{A.add(malha(new T.TorusGeometry(.80,.07,16,80),mat("#2b2138",{roughness:.7}),[0,.80,0],[PI/2,0,0]));const c=P(0,.80,.02);p(new RoundedBoxGeometry(.98,.36,.24,8,.12),mat("#fff1dc",{roughness:.4}),c,[-.55,0,0]);p(new RoundedBoxGeometry(.82,.25,.2,8,.1),mat("#ff8f3f",{roughness:.06,clearcoat:1,metalness:.3}),[c[0],c[1]+.03,c[2]+.06],[-.55,0,0])};
const sanfona=({G})=>{const b=new T.Group(),v=mat("#c3313a",{roughness:.3,clearcoat:.7}),f=mat("#fff1dc",{roughness:.6}),d=mat("#2b2138",{roughness:.6});for(const l of[-1,1])b.add(malha(new RoundedBoxGeometry(.24,.82,.44,6,.05),v,[l*.60,0,0]));for(let i=0;i<9;i++)b.add(malha(new RoundedBoxGeometry(.08,i%2?.70:.60,i%2?.38:.30,3,.02),i%2?f:d,[-.42+i*.105,0,0]));for(let i=0;i<5;i++)b.add(malha(new RoundedBoxGeometry(.05,.11,.05,3,.015),f,[.62,-.28+i*.14,.235]));em(G,b,[0,-.42,1.34],[-.05,0,.08])};

// A equipe, na ordem da fila, e quem aparece de surpresa na abertura do site.
const PERSONAGENS={
 architect:m=>personagem("arquiteto",{olhar:[-.2,-1],palpebra:[.2,.2],sobr:{a:[.1,.1]},bracos:[{para:L(.88,-.55,1.22)},{para:[.88,-.55,1.22]}],veste:q=>{boina(q);q.G.add(cachecol("#ffb52e"));mapa(q)}},m),
 coder:m=>personagem("coder",{olho:1.12,olhar:[0,-.7],bico:.4,bracos:[{para:L(.68,-.62,1.22)},{para:[.68,-.62,1.22]}],veste:q=>{gorro(q);fones(q);notebook(q)}},m),
 reviewer:m=>personagem("revisor",{palpebra:[.35,0],olhar:[.3,0],sobr:{y:.80,a:[.25,-.2],dy:[-.02,.08]},bracos:[{},{de:[.95,.1,.25],via:[1.25,-.35,.75],para:[.80,-.02,1.32]}],veste:q=>{topete(q,1,.16);q.G.add(cachecol("#8a4fd0"));const c=q.P(.30,.50,.26);em(q.G,lupa(),c);if(!q.modo.pisca)q.p(E,mat("#0b0d1a",{roughness:.1,clearcoat:1}),q.P(.29,.5,.05),[-.25,.3,0],[.165,.235,.07]);if(!q.modo.pisca)q.p(E,mat("#ffffff",{emissive:"#ffffff",emissiveIntensity:.5}),q.P(.34,.59,.125),[0,0,0],[.05,.06,.014])}},m),
 devops:m=>personagem("devops",{palpebra:[.15,.15],sobr:{y:.70,a:[.2,.2],r:.045},bicoX:1,bracos:[{via:L(1.52,-.25,.1),para:L(1.05,-.66,.4)},{para:[1.42,-.42,.42]}],veste:q=>{capacete(q,true);cinto(q);em(q.G,caixa(),[1.50,-.52,.50],[0,-.25,0])}},m),
 guide:m=>personagem("guia",{sobr:{y:.76,a:[.12,.12],r:.042},bico:.45,bracos:[{},m.folha?{}:{para:[1.42,.92,.3]}],veste:q=>{topete(q,3,.2);q.G.add(cachecol(),mochila())}},m),
 master:m=>personagem("mestre",{fechado:[true,true],bracos:[m.golpe?{de:L(.93,.2,.25),para:L(.72,.30,1.60)}:{},{}],s:[1.10,.94,1.08],veste:q=>{quimono(q,true);palha(q,{r:1.5,h:.70});sabio(q,{barba:.72,larga:1.15})}},m),
 snowboarder:m=>personagem("prancha",{sobr:{y:.60,a:[.1,.1],l:.1},bico:.6,bicoX:1,olho:.95,bracos:[{},{para:[1.30,-.25,.55]}],veste:q=>{goggles(q);topete(q,4,.2);em(q.G,prancha(),[1.46,-.02,.62],[0,-.55,-.06])}},m),
 accordionist:m=>personagem("sanfona",{fechado:[true,true],bico:.9,sobr:{y:.76,a:[-.2,-.2]},bracos:[{para:L(.86,-.42,1.20)},{para:[.86,-.42,1.20]}],veste:q=>{topete(q,2,.16);q.G.add(cachecol("#2f9e8f"));sanfona(q)}},m),
 fisher:m=>personagem("peixes",{olho:1.1,olhar:[0,1],bico:.35,sobr:{y:.82,a:[-.25,-.25]},bracos:[{para:L(1.05,.98,.1)},{para:[1.05,.98,.1]}],veste:q=>["#ff8f6b","#6bc7ff","#ffd35c"].forEach((c,i)=>em(q.G,peixe(c,.82),[(i%2?-.06:.07),1.27+i*.155,.12],[0,i%2?PI-.25:.25,i%2?.06:-.05]))},m)};

const DIRECAO={
 hoje:()=>["arquiteto","coder","revisor","devops"].map(a=>{const g=new T.Group(),q=pinguim(a);q.position.y=1.275;g.add(q);return g}),
 silhuetas:()=>[
  personagem("arquiteto",{s:[.80,1.32,.82],palpebra:[.28,.28],sobr:{y:.76,a:[.12,-.12],dy:[0,.05]},veste:boina}),
  personagem("coder",{s:[.88,.70,.90],olho:1.28,bico:.7,bracos:[{para:L(1.42,-.1,.25)},{para:[1.42,-.1,.25]}],veste:q=>{fones(q,1.3);topete(q,4,.2)}}),
  personagem("revisor",{s:[1.27,.98,1.18],olho:.9,palpebra:[.2,.2],olhar:[.5,0],veste:q=>{oculos(q,{r:.27});topete(q,1,.16)}}),
  personagem("devops",{s:[1.22,1.14,1.05],gordo:1.4,sobr:{y:.70,a:[.24,.24],r:.05,l:.2},bicoX:1,bracos:[{para:L(1.36,-.55,.3)},{para:[1.36,-.55,.3]}],veste:capacete}),
  personagem("mestre",{s:[1.24,.80,1.16],fechado:[true,true],bracos:[{},{para:[1.30,-.15,.5]}],veste:q=>{quimono(q);em(q.G,cajado(2.5),[1.34*1.24,-1.02,.62])}})],
 atitude:()=>[
  personagem("arquiteto",{olhar:[.9,1],palpebra:[.12,0],sobr:{a:[.05,.3],dy:[0,.12]},bicoX:-1,bracos:[{de:L(.93,.05,.3),via:L(.80,-.42,.80),para:[.12,-.36,1.12]},{de:[.95,.05,.35],via:[.92,-.38,.80],para:[.26,.13,1.18]}],veste:boina}),
  personagem("coder",{olho:1.22,bico:1.25,sobr:{a:[.2,.2],y:.80},pe:[.12,.12],bracos:[{para:L(1.42,1.02,.25)},{para:[1.42,1.02,.25]}],veste:q=>{fones(q);topete(q,4,.24);q.G.position.y+=.38;q.G.rotation.z=.10}}),
  personagem("revisor",{palpebra:[.42,.30],inclPalp:-.15,olhar:[-1,-.1],sobr:{y:.80,a:[.35,-.25],dy:[-.05,.09]},bicoX:1,bracos:[{de:L(.95,.1,.3),via:L(1.18,-.2,.75),para:L(.60,.40,1.02)},{}],veste:q=>{oculos(q,{y:.42});topete(q,1,.16);q.G.rotation.x=.09}}),
  personagem("devops",{palpebra:[.22,0],fechado:[false,true],sobr:{y:.70,a:[.25,-.15],r:.045},bico:.35,bicoX:1,bracos:[{via:L(1.52,-.25,.1),para:L(1.05,-.70,.4)},{via:[1.52,-.25,.1],para:[1.05,-.70,.4]}],veste:q=>{capacete(q);q.G.rotation.x=-.07}}),
  personagem("mestre",{fechado:[true,true],pe:[0,.42],bracos:[{para:L(1.62,.62,.35)},{de:[.95,.2,.25],para:[1.35,.42,1.15]}],veste:q=>{quimono(q);q.G.rotation.z=.13}})],
 expedicao:()=>["architect","coder","reviewer","devops","master"].map(n=>PERSONAGENS[n]({}))};
const LAR=()=>mat("#ff8a2b",{roughness:.38});
// inclina só o corpo: os pés ficam sempre no chão
const velho=(o,{x=0,z=0,y=0,mao}={})=>{const F=new T.Group(),c=personagem("mestre",{s:[1.10,.94,1.08],fechado:[true,true],...o,veste:q=>{quimono(q,true);palha(q,{r:1.5,h:.70});sabio(q,{barba:.72,larga:1.15})}},{folha:true}),K=new T.Group();c.position.y=1.2;K.add(c);K.rotation.set(x,0,z);K.position.y=y;F.add(K);
 for(const l of[-1,1])for(const d of[-1,0,1])F.add(malha(E,LAR(),[l*.44+d*.12,.075,.60-Math.abs(d)*.05],[0,d*.25,0],[.10,.075,.27]));
 if(mao){const m=mat("#d9b77c",{roughness:.9}),[a,b]=mao;F.add(malha(tubo([[a[0],a[1]+6,a[2]],[a[0],a[1]+2,a[2]],a,b,[b[0]+.02,b[1]-.45,b[2]+.03],[b[0]+.10,.05,b[2]+.12]],.045),m))}return F};
const MESTRES={
 parado:()=>velho({bracos:[{para:L(.95,-.42,-.75)},{para:[.95,-.42,-.75]}]}),
 alcanca:()=>velho({bracos:[{de:L(.85,.0,.35),via:L(.55,-.20,1.15),para:[.62,.02,1.50]},{de:[.90,.2,.2],via:[1.15,.35,.75],para:[.80,.72,1.42]}]},{x:-.03,mao:[[.80,1.98,1.52],[.72,1.25,1.60]]}),
 puxa:()=>velho({bracos:[{de:L(.85,.0,.35),via:L(.55,-.40,1.15),para:[.60,-.42,1.46]},{de:[.90,.2,.2],via:[1.18,.0,.80],para:[.80,.12,1.46]}]},{x:-.17,z:.05,mao:[[.78,1.55,1.30],[.68,.98,1.42]]}),
 reverencia:()=>velho({bracos:[{de:L(.85,.05,.3),via:L(.75,-.30,1.05),para:L(.10,-.16,1.55)},{de:[.85,.05,.3],via:[.75,-.30,1.05],para:[.10,-.16,1.55]}]},{x:.13,y:.03}),
};
export{PERSONAGENS,DIRECAO,MESTRES,personagem,quimono,palha,sabio};
