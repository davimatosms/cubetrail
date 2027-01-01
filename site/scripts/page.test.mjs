// Confere a página pronta, em dist/: links, imagens, privacidade e download.
import assert from "node:assert/strict";
import { existsSync, globSync, readFileSync } from "node:fs";
import { test } from "node:test";

const read = (path) => readFileSync(new URL(path, import.meta.url), "utf8");
const html = read("../dist/index.html");
const tags = (name) => html.match(new RegExp(`<${name}\\b[^>]*>`, "g")) ?? [];
const attribute = (tag, name) => tag.match(new RegExp(`\\b${name}="([^"]*)"`))?.[1];

test("todo link interno tem destino", () => {
  for (const tag of tags("a")) {
    const href = attribute(tag, "href");
    if (href?.startsWith("#")) assert.ok(html.includes(`id="${href.slice(1)}"`), `sem destino: ${href}`);
  }
});

test("toda imagem existe, tem descrição e tamanho reservado", () => {
  for (const tag of tags("img")) {
    const src = attribute(tag, "src");
    assert.ok(existsSync(new URL(`../dist/${src}`, import.meta.url)), `não existe: ${src}`);
    assert.notEqual(attribute(tag, "alt"), undefined, `sem alt: ${src}`);
    assert.ok(attribute(tag, "width") && attribute(tag, "height"), `sem tamanho: ${src}`);
  }
  assert.ok(existsSync(new URL("../dist/images/share.png", import.meta.url)));
});

test("nada é carregado de outro site", () => {
  for (const tag of [...tags("script"), ...tags("img"), ...tags("source"), ...tags("iframe")]) assert.doesNotMatch(tag, /(?:src|srcset)="(?:https?:)?\/\//);
  for (const tag of tags("link").filter((link) => !link.includes('rel="canonical"'))) assert.doesNotMatch(tag, /href="(?:https?:)?\/\//);
  for (const path of globSync(new URL("../dist/assets/*.css", import.meta.url).pathname)) assert.doesNotMatch(readFileSync(path, "utf8"), /url\(["']?(?:https?:)?\/\//);
});

test("os títulos seguem a ordem", () => {
  const levels = tags("h[1-6]").map((tag) => Number(tag[2]));
  assert.equal(levels.filter((level) => level === 1).length, 1);
  levels.reduce((previous, level) => (assert.ok(level <= previous + 1, `h${previous} seguido de h${level}`), level), 0);
});

test("o botão de baixar leva ao instalador do Mac", () => {
  const downloads = tags("a").filter((tag) => /\sdownload[\s>]/.test(tag)); // main.ts abre o guia de instalação por este atributo.
  assert.equal(downloads.length, 3);
  for (const tag of downloads) assert.equal(attribute(tag, "href"), "https://github.com/davimatosms/cubetrail/releases/latest/download/CubeTrail.dmg");
});
