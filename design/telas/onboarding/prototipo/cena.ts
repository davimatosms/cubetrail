import * as THREE from "three";
import { createPenguin } from "@/shared/penguin3d/penguin";
import { createCampfire, createGround, createMountains, createPine, createSky, createSnowfall, createSnowPaint, createTent, findSnowHeight } from "@/shared/penguin3d/scenery";
import { paint } from "@/shared/penguin3d/shapes";
import { createRenderer, createStudio, createSun } from "@/shared/penguin3d/stage";
export type Look = { id: string; color: any; accessory: any };
// largura visível, alvo x, alvo y: a mesma cena, só a câmera anda
const VISTAS: Record<number, number[]> = { 1: [18.5, -3.9, 3.1], 2: [11.5, -2.5, 2.35], 3: [25, 0, 5.2], 4: [22, -2, 0.9] };
const PINHEIROS = [[-12.5,-8,1.45],[-10.2,-11,1.15],[-7,-14,1.2],[-3.2,-15,1],[3.5,-14.5,1.1],[12.6,-9,1.5],[10.4,-13,1.2],[15,-12,1.4],[-15.5,-12,1.5],[-18,-9,1.6],[19,-10,1.6]];
const suave = (t: number) => (t < 0.5 ? 4 * t ** 3 : 1 - (-2 * t + 2) ** 3 / 2);
export function criaCena(guia: Look) {
  const parado = matchMedia("(prefers-reduced-motion: reduce)").matches;
  const renderer = createRenderer(innerWidth, innerHeight), scene = new THREE.Scene();
  scene.environment = createStudio(renderer, 0.7).texture; scene.environmentIntensity = 0.95; scene.background = createSky();
  const fog = new THREE.Fog("#3f5397"); scene.fog = fog;
  scene.add(createSun({ color: "#d3dfff", intensity: 1.9, position: [-7, 11, 15], range: 15, shadowSize: 2048 }), new THREE.HemisphereLight("#9db2ff", "#55649c", 1));
  const neve = createSnowPaint(), verde = paint("#1f5a55", { roughness: 0.9 });
  scene.add(createGround(findSnowHeight, neve), createMountains());
  for (const [x, z, s] of PINHEIROS) { const p = createPine(s, neve, verde); p.position.set(x, findSnowHeight(x, z) + 0.15, z); p.rotation.y = x; scene.add(p); }
  const barraca = createTent(); barraca.position.set(5.1, 0.05, -4.4); barraca.rotation.y = -0.38;
  const fogo = createCampfire(); fogo.root.position.set(1.7, findSnowHeight(1.7, -1.6), -1.6);
  const floco = createSnowfall(26); scene.add(barraca, fogo.root, floco.root);
  const camera = new THREE.PerspectiveCamera(17, 1, 0.1, 220);
  const poe = (p: any, x: number, z: number) => { p.root.position.set(x, findSnowHeight(x, z) - 0.03, z); p.root.rotation.y = -x * 0.03; };
  const chefe = createPenguin(guia, "idle"); poe(chefe, -0.6, 0.4); scene.add(chefe.root);
  let tam = "";
  let gente: { p: any; x: number; de: number; atraso: number }[] = [], chegou = 0, passo = 1, de = VISTAS[1], desde = -9, agora = 0;
  const vista = () => { const t = parado ? 1 : suave(Math.min(1, (agora - desde) / 1.5)); return VISTAS[passo].map((v, i) => de[i] + (v - de[i]) * t); };
  const quadro = () => {
    const [larg, x, alvo] = vista(), y = alvo - (passo === 4 ? Math.max(0, 900 - innerHeight) * 0.0095 * (parado ? 1 : suave(Math.min(1, (agora - desde) / 1.5))) : 0), a = innerWidth / innerHeight, w = Math.max(larg, larg * a / 1.6);
    const d = w / 2 / (Math.tan(THREE.MathUtils.degToRad(8.5)) * a);
    if (tam !== innerWidth + "x" + innerHeight) { tam = innerWidth + "x" + innerHeight; renderer.setSize(innerWidth, innerHeight); } camera.aspect = a; camera.position.set(x, y + 1.15, d); camera.lookAt(x, y, 0); camera.updateProjectionMatrix(); fog.near = d + 4; fog.far = d + 75;
    fogo.animate(agora + 10); floco.animate(parado ? 0 : agora + 10); chefe.animate(agora + 10, parado ? Infinity : 0.016);
    for (const g of gente) { const t = parado ? 1 : Math.min(1, Math.max(0, (agora - chegou - g.atraso) / 1.5)), s = 1 - (1 - t) ** 3, px = g.de + (g.x - g.de) * s; g.p.root.position.set(px, findSnowHeight(px, 0.5) - 0.03 + Math.abs(Math.sin(t * Math.PI * 5)) * 0.28 * (1 - t), 0.5); g.p.animate(agora + 10, 0.016); }
    renderer.render(scene, camera);
  };
  const inicio = performance.now();
  const roda = () => { agora = (performance.now() - inicio) / 1000; quadro(); requestAnimationFrame(roda); };
  document.getElementById("cena")!.append(renderer.domElement); roda();
  return {
    vai(n: number) { de = vista(); passo = n; desde = agora; if (n < 4) { gente.forEach((g) => scene.remove(g.p.root)); gente = []; chefe.root.visible = n !== 3; } chefe.setState(n === 2 ? "done" : "idle"); },
    chegam(equipe: Look[]) { chefe.root.visible = false; chegou = agora + 0.3; const e = Math.min(3.5, 14 / equipe.length); fogo.root.position.x = equipe.length % 2 ? 1.75 : 0; gente = equipe.map((q, i) => { const p = createPenguin(q, "done"), x = (i - (equipe.length - 1) / 2) * e; scene.add(p.root); p.root.position.x = 30; return { p, x, de: x + 16, atraso: i * 0.13 }; }); },
  };
}
