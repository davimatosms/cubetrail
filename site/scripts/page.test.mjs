// Confere a página pronta, em dist/: links, imagens, privacidade e comandos de instalação.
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
  assert.ok(existsSync(new URL("../dist/imagens/compartilhar.png", import.meta.url)));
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

test("os comandos de instalação são os mesmos do README", () => {
  const code = html.match(/<code>([\s\S]*?)<\/code>/)?.[1]?.replaceAll("&amp;", "&") ?? "";
  const readme = read("../../README.md");
  assert.ok(code.split("\n").length >= 4);
  for (const command of code.split("\n")) assert.ok(readme.includes(command), `fora do README: ${command}`);
});
