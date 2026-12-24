import {T,pinguim,bloco,gelo,ceu,tira,mat,malha,cachecol,mochila,nuvem,terreno,crista,fbm,massa,sol} from "./base.js";
const c=new T.Scene();c.environment=ceu("#1f6fe8","#b9dcff",.5);c.background=c.environment;c.environmentIntensity=.9;
c.add(sol("#ffe2b8",3.6,[9,8,6]));
const neve=(x,z)=>-1.2+1.9*Math.exp(-((x+3.4)**2/26+(z-1)**2/14))+fbm(x*.22,z*.22,4)*.9+fbm(x*1.6,z*1.6,3)*.06;
c.add(terreno(70,420,neve,(t,x,y,z)=>t.set("#f7fbff")));
const mont=terreno(120,520,(x,z)=>{const d=Math.max(0,1-Math.hypot(x*.021,(z+2)*.03));return -4+crista(x*.045+3,z*.045,7)*34*d*(.55+.45*Math.min(1,Math.max(0,(x+20)/45)))},(t,x,y,z,n)=>{t.set("#f3f8ff").lerp(new T.Color("#4b6fae"),Math.min(1,Math.max(0,(.72-n)*4)))});mont.position.set(6,-2,-62);c.add(mont);
const h=pinguim("logo",{braco:[.35,2.2],olhar:[.8,.8]});h.add(cachecol());h.add(mochila());h.position.set(-1.9,neve(-1.9,3.2)+1.2,3.2);h.rotation.set(-.05,.62,0);h.scale.setScalar(.98);c.add(h);
const passos=[["arquiteto",1.7,.1,1.0],["coder",4.1,1.25,-.4],["revisor",6.6,2.45,-1.9],["devops",9.3,3.75,-3.6]];
for(const[a,x,y,z]of passos){const b=bloco(1.9,1.5,1.9,.3,gelo({tinta:"#55b4ff",dist:2.6}),.05);b.position.set(x,y,z);b.rotation.y=.35;c.add(b);const p=pinguim(a,{braco:[.4,a==="devops"?2.4:.6]});p.scale.setScalar(.66);p.position.set(x,y+.75+.84,z);p.rotation.y=-.25;c.add(p)}
for(const[x,y,z,e,s]of[[3.2,8.6,-17,1.9,11],[14.5,5.0,-15,2.2,23]]){const n=nuvem(s,e);n.position.set(x,y,z);c.add(n)}
const k=new T.PerspectiveCamera(34,1800/1125,.1,300);k.position.set(1.4,3.0,16);k.lookAt(1.4,2.75,0);
export default()=>tira(c,k,1800,1125,150);
