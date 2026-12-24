import {T,pinguim,ceu,tira,sol,cachecol} from "./base.js";
const[a,pose]=window.ARG.split("-"),nada=pose==="nada",c=new T.Scene();c.environment=ceu(nada?"#eaf7ff":"#a9d4ff",nada?"#86b4dd":"#eef5ff",.6);c.background=null;if(!nada)c.add(sol("#fff2e0",2.6,[-4,7,8]));else c.environmentIntensity=1.15;
const p=pinguim(a,{braco:nada?[1.3,1.3]:pose==="oi"?[.45,2.4]:[.45,.6]});if(a==="logo"&&!nada)p.add(cachecol());if(nada){p.rotation.set(.1,.35,-.72)}else p.rotation.y=pose==="lado"?.7:-.15;c.add(p);
const k=new T.PerspectiveCamera(24,1,.1,100);k.position.set(0,.7,9.8);k.lookAt(0,.08,0);export default()=>tira(c,k,800,800,110);
