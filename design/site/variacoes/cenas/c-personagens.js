// O estudo das três direções. Argumento: hoje, silhuetas, atitude ou expedicao.
import {T,mat,ceu,tira,sol} from "./base.js";
import {DIRECAO} from "./personagens.js";
const c=new T.Scene();c.environment=ceu("#cfe0ff","#f6efff",.6);c.environmentIntensity=.95;c.background=new T.Color("#ddd7fb");c.add(sol("#fff0dc",2.5,[-5,9,8]));
const chao=new T.Mesh(new T.PlaneGeometry(200,200),mat("#e4defa",{roughness:1}));chao.rotation.x=-Math.PI/2;c.add(chao);
const fila=DIRECAO[window.ARG]();const passo=3.6;fila.forEach((q,i)=>{const x=(i-(fila.length-1)/2)*passo;q.position.x=x;q.rotation.y=-x*.022;c.add(q)});
const k=new T.PerspectiveCamera(18,1800/470,.1,200);k.position.set(0,2.9,17.2);k.lookAt(0,1.72,0);
export default()=>tira(c,k,1800,470,140,{exp:1});
