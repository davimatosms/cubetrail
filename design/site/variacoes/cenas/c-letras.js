import {T,pinguim,ceu,tira,mat,malha,nuvem,bloco,gelo,sol} from "./base.js";
import {TTFLoader} from "three/addons/loaders/TTFLoader.js";import {Font} from "three/addons/loaders/FontLoader.js";import {TextGeometry} from "three/addons/geometries/TextGeometry.js";
export default async()=>{const c=new T.Scene();c.environment=ceu("#3f9bff","#cfe9ff",.55);c.background=ceu("#1f7cf2","#8fcbff",.75);c.add(sol("#fff1da",3.2,[-5,9,9]));
const f=new Font(new TTFLoader().parse(await(await fetch("/Nunito-Black.ttf")).arrayBuffer()));let x=0;const G=new T.Group(),m1=mat("#ffffff",{roughness:.22}),m2=mat("#2f86ff",{roughness:.2});
[..."CubeTrail"].forEach((l,i)=>{const g=new TextGeometry(l,{font:f,size:2,depth:.34,curveSegments:24,bevelEnabled:true,bevelThickness:.30,bevelSize:.13,bevelSegments:14});g.computeBoundingBox();const b=g.boundingBox;const w=b.max.x-b.min.x;const k=malha(g,i<4?m1:m2,[x-b.min.x,Math.sin(i*1.4)*.10,0],[0,0,Math.sin(i*2.1)*.045]);G.add(k);x+=w+.07});G.position.set(-x/2,1.4,0);G.rotation.x=-.06;c.add(G);
const l=pinguim("logo",{braco:[.4,2.3]});l.scale.setScalar(.62);l.position.set(-1.05,3.84,.35);l.rotation.set(0,.1,.05);c.add(l);const d=pinguim("coder",{braco:[1.2,.6]});d.scale.setScalar(.5);d.position.set(4.0,3.9,.3);d.rotation.set(0,-.3,-.06);c.add(d);
for(const[X,Y,Z,e,s]of[[-7.6,.2,1.5,1.25,5],[7.2,.0,2,1.35,11],[-6.8,5.6,-5,1.4,23],[7.6,5.7,-4,1.25,31],[0,-1.0,3,1.1,47]]){const n=nuvem(s,e);n.position.set(X,Y,Z);c.add(n)}
const k=new T.PerspectiveCamera(30,1800/1000,.1,100);k.position.set(0,2.2,17.5);k.lookAt(0,2.15,0);return tira(c,k,1800,1000,140)}
