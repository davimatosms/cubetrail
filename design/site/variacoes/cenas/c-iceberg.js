import {T,ceu,tira,mat,fbm,crista,sol,ruido,pinguim,cachecol} from "./base.js";
const c=new T.Scene();c.environment=ceu("#7ab8ff","#dff0ff",.6);c.background=null;c.add(sol("#fff0dc",3.4,[-6,9,7]));
const g=new T.IcosahedronGeometry(1,150),P=g.attributes.position,v=new T.Vector3();for(let i=0;i<P.count;i++){v.fromBufferAttribute(P,i);const y=v.y;let r=1+crista(v.x*1.3+4,v.y*1.3+v.z,5)*.55+fbm(v.x*4,v.y*4,3,v.z*4)*.10;const F=.16;const q=x=>Math.round(x/F)*F;r=r*.72+q(r)*.28;const lar=y>0.0?(1-y*.55):1.05-Math.pow(-y,1.6)*.55;v.set(v.x*r*2.9*lar,y>0?y*r*2.1:y*r*5.4,v.z*r*2.4*lar);P.setXYZ(i,v.x,v.y,v.z)}g.computeVertexNormals();
const N=g.attributes.normal,C=new Float32Array(P.count*4),t=new T.Color();for(let i=0;i<P.count;i++){const y=P.getY(i),n=N.getY(i);t.set("#ffffff");if(y<.05)t.lerp(new T.Color("#58b9f2"),Math.min(1,.45-y*.09));else t.lerp(new T.Color("#9fd0f5"),Math.max(0,.5-n)*.9);C.set([t.r,t.g,t.b,1],i*4)}g.setAttribute("color",new T.BufferAttribute(C,4));
c.add(new T.Mesh(g,mat("#ffffff",{vertexColors:true,roughness:.42,clearcoat:.3,clearcoatRoughness:.3})));
const k=new T.OrthographicCamera(-4.6,4.6,4.4,-9.2,.1,100);k.position.set(0,0,30);
export default()=>tira(c,k,1100,1626,120);
