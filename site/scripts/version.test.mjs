import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { test } from "node:test";

const read = (path) => readFileSync(new URL(path, import.meta.url), "utf8");

// O app lê version.json para avisar que há versão nova.
test("version.json tem a mesma versão que a página mostra", () => {
  const shown = new Set(read("../index.html").match(/\b\d+\.\d+\.\d+\b/g));
  assert.deepEqual([...shown], [JSON.parse(read("../public/version.json")).version]);
});
