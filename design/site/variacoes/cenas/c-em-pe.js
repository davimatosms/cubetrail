// A equipe em pé, com fundo transparente. Argumento: um nome de PERSONAGENS.
import {T,ceu,tira,sol} from "./base.js";
import {PERSONAGENS} from "./personagens.js";
const c=new T.Scene();c.environment=ceu("#a9d4ff","#eef5ff",.6);c.background=null;c.add(sol("#fff2e0",2.6,[-4,7,8]));
const p=PERSONAGENS[window.ARG]({});p.rotation.y=-.12;p.position.y=-1.275;c.add(p);
const k=new T.PerspectiveCamera(24,1,.1,100);k.position.set(0,.7,9.8);k.lookAt(0,.08,0);export default()=>tira(c,k,800,800,110);
