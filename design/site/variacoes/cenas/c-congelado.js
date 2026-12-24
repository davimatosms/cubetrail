import {T,pinguim,bloco,gelo,tira,mat,malha,ceu} from "./base.js";
const a=window.ARG,cor={arquiteto:"#8b78ff",coder:"#45a8ff",revisor:"#3fe0be",devops:"#ff86b6",logo:"#6cc6ff"}[a];const c=new T.Scene();c.environment=ceu("#0a1838","#02040a",.8);c.environmentIntensity=.6;c.background=new T.Color("#000000");
const p=pinguim(a,{braco:[.55,.55]});p.position.y=1.55;p.scale.setScalar(.9);p.rotation.y=.1;c.add(p);const b=bloco(3.1,3.3,3.1,.42,gelo({tinta:cor,dist:7,m:{ior:1.10}}),.05);b.position.y=1.68;b.rotation.y=.1;c.add(b);
const luz=(k,i,w,h,x,y,z)=>{const l=new T.RectAreaLight(k,i,w,h);l.position.set(x,y,z);l.lookAt(0,1.7,0);c.add(l)};luz("#ffffff",13,3,3,-4,6,6);luz(cor,16,2,5,6,3,-3);luz(cor,12,2,4,-6,2.5,-3);luz("#ffffff",11,2,2,2,3,8);
c.add(malha(new T.PlaneGeometry(200,200),mat("#0a0e18",{roughness:.15,clearcoat:1,clearcoatRoughness:.03}),[0,0,0],[-Math.PI/2,0,0]));
const k=new T.PerspectiveCamera(28,1,.1,100);k.position.set(0,2.3,11);k.lookAt(0,1.75,0);export default()=>tira(c,k,800,800,200,{rebotes:12});
