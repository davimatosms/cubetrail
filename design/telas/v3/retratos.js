// Fotos do 3D para as telas paradas.
const retratos3d = {};
function corpo3d(agente, estado, altura, fator = 0.98) {
  const larg = Math.round(altura * fator), chave = `${larg}x${altura}`, r = (retratos3d[chave] ??= CubeTrail3D.retrato(larg, altura, 3)), m = r.monta(agente, estado);
  for (let i = 0; i < 40; i++) m.desenha(4.4 + i * 0.03, 0.03);
  return `<img alt="penguin ${estado}" src="${r.tela.toDataURL()}" width="${larg}" height="${altura}" style="display:block;flex-shrink:0">`;
}
function rosto3d(agente, estado, lado) {
  const r = (retratos3d[`b${lado}`] ??= CubeTrail3D.retrato(lado, lado, 3)), m = r.monta(agente, estado, { busto: true });
  for (let i = 0; i < 40; i++) m.desenha(4.4 + i * 0.03, 0.03);
  const t = Object.assign(document.createElement("canvas"), { width: lado * 3, height: lado * 3 }), g = t.getContext("2d"), [a, b] = CubeTrail3D.CORES[agente.color], f = g.createLinearGradient(0, 0, lado * 3, lado * 3);
  f.addColorStop(0, a); f.addColorStop(1, b); g.beginPath(); g.roundRect(0, 0, lado * 3, lado * 3, lado * 0.93); g.clip(); g.fillStyle = f; g.fillRect(0, 0, lado * 3, lado * 3); g.drawImage(r.tela, 0, 0);
  return `<img alt="face ${estado}" src="${t.toDataURL()}" width="${lado}" height="${lado}" style="display:block;flex-shrink:0">`;
}
/** Nomes da mesma fila ficam na mesma altura. */
const alinha = (pes) => { const n = pes.length, corte = n > 6 ? Math.ceil(n / 2) : n, alto = (l) => Math.max(...l.map((p) => p[1])); return pes.map(([x], i) => [x, i < corte ? alto(pes.slice(0, corte)) : alto(pes.slice(corte))]); };
const etiquetas = (agentes, pes, largura, pequeno) => agentes.map((a, i) => `<a data-agente style="position:absolute;left:${pes[i][0] - 70}px;width:140px;top:${pes[i][1] + 5}px;display:flex;flex-direction:column;align-items:center;text-align:center"><span style="font-size:${pequeno ? 12 : 13}px;line-height:16px;font-weight:600;color:#fff;text-shadow:0 1px 4px #0e163e">${a.name}</span><span style="font-size:${pequeno ? 11 : 12}px;line-height:16px;padding:0 7px;border-radius:8px;${a.state === "waiting" ? "background:#ff9a4a;color:#17171b;font-weight:600" : "color:#fff;text-shadow:0 1px 4px #0e163e"}">${a.text ?? TEXTO_DO_ESTADO[a.state]}</span></a>`).join("");
function campo3d(largura, altura, agentes) {
  const c = CubeTrail3D.acampamento(largura, altura, agentes, 2);
  for (let i = 0; i < 40; i++) c.desenha(4.4 + i * 0.03, 0.03);
  const t = Object.assign(document.createElement("canvas"), { width: largura * 2, height: altura * 2 }), g = t.getContext("2d");
  g.beginPath(); g.roundRect(0, 0, largura * 2, altura * 2, 40); g.clip(); g.drawImage(c.tela, 0, 0);
  const sombra = g.createLinearGradient(0, altura * (agentes.length > 6 ? 1.62 : 1.1), 0, altura * 2); sombra.addColorStop(0, "rgba(14,22,62,0)"); sombra.addColorStop(1, "rgba(14,22,62,.78)"); g.fillStyle = sombra; g.fillRect(0, 0, largura * 2, altura * 2);
  const pes = alinha(c.pes()); c.fecha();
  return `<section aria-label="Camp" style="position:relative;width:${largura}px;height:${altura}px"><img alt="camp" src="${t.toDataURL("image/png")}" width="${largura}" height="${altura}" style="display:block">${etiquetas(agentes, pes, largura, agentes.length > 6)}</section>`;
}

/** O avatar redondo do app, parado no estado pedido. */
function avatar(agente, estado, lado) {
  const a = AvatarDoApp.createStillAvatar(agente, estado, 128), r = Object.assign(document.createElement("canvas"), { width: 256, height: 256 }), g = r.getContext("2d");
  a.draw(0, Infinity);
  g.arc(128, 128, 128, 0, 7);
  g.clip();
  g.drawImage(a.canvas, 0, 0, 256, 256);
  return `<img alt="avatar ${estado}" src="${r.toDataURL()}" width="${lado}" height="${lado}" style="display:block;flex-shrink:0">`;
}
