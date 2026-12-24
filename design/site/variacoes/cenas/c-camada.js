import {T,pinguim,ceu,tira,mat,terreno,crista,fbm,sol,cachecol} from "./base.js";
const c=new T.Scene();c.environment=ceu("#1c56cf","#ffd9bf",.62);c.background=null;c.environmentIntensity=1.05;c.add(sol("#ffb27a",5,[-14,8,9]));
const alt=(x,z)=>{const cone=(a,b,R)=>Math.pow(Math.max(0,1-Math.hypot(x-a+fbm(x*.07,z*.07,3)*9,(z-b))/R),1.25);const p=cone(3,-44,40),q=cone(-31,-56,34)*.72,r=cone(38,-60,36)*.7;const e=Math.max(p,q,r);return -5+e*12.5+crista(x*.055+1.3,z*.055+2,7)*(2.5+9.5*Math.min(1,e*1.6))};
if(window.ARG!=='neve')c.add(terreno(170,760,alt,(t,x,y,z,n)=>{const e=Math.min(1,Math.max(0,(.56-n+fbm(x*.35,z*.35,3)*.22)*4.5));t.set("#fbfaff").lerp(new T.Color("#59658f"),e)}));
const nv=(x,z)=>.2+fbm(x*.16+5,z*.16,4)*.7+fbm(x*1.2,z*1.2,3)*.08-Math.max(0,3-z)*.32;const f=terreno(44,420,(x,z)=>nv(x,z+9),(t)=>t.set("#f4f6ff"));f.position.set(0,0,9);if(window.ARG!=='montanha')c.add(f);
const k=new T.PerspectiveCamera(41,1800/1300,.1,400);k.position.set(0,2.6,16);k.lookAt(0,4.55,0);
export default()=>tira(c,k,3200,2311,110);
