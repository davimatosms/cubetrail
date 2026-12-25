import {T,ceu,tira,mat,malha,sol,terreno,crista,fbm,nuvem} from "./base.js";
import {PERSONAGENS} from "./personagens.js";
const a=window.ARG,[topo,base,cs,i]={architect:["#5b3fd0","#ffb8d8","#ffb0c8",3.6],coder:["#0f62e6","#bfe2ff","#fff2dc",3.4],reviewer:["#0a8f8a","#d9fff0","#fff6c8",3.2],devops:["#c23a86","#ffd9a0","#ffc48a",4.2],guide:["#16308f","#9cc8ff","#ffe8d0",3]}[a];
const c=new T.Scene();c.environment=ceu("#8fb8f5","#eaf1ff",.5);c.background=ceu(topo,base,.5);c.add(sol("#fff1e2",i*.8,[-6,7,8]));
const m=terreno(120,420,(x,z)=>-5+crista(x*.05+a.length*1.7,z*.05,7)*24*Math.max(0,1-Math.hypot(x*.02,(z+6)*.034)),(t,x,y,z,n)=>{t.set("#f6f8ff").lerp(new T.Color(topo),Math.min(.75,Math.max(0,(.7-n)*3)))});m.position.set(4,-1.5,-46);c.add(m);
c.add(terreno(40,260,(x,z)=>-1.25+fbm(x*.25,z*.25,4)*.35+Math.max(0,-z-3)*-.05,t=>t.set("#f7f9ff")));
const p=PERSONAGENS[a]({});p.rotation.y=-.12;p.position.y=-1.155;c.add(p);
const k=new T.PerspectiveCamera(27,760/960,.1,300);k.position.set(.2,.75,11.2);k.lookAt(0,.55,0);export default()=>tira(c,k,760,960,150);
