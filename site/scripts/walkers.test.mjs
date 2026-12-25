// Confere o visitante surpresa da abertura.
import assert from "node:assert/strict";
import { test } from "node:test";
import { pickVisitor } from "../src/walkers.ts";

test("um visitante aparece em uma de cada dez visitas", () => {
  assert.equal(pickVisitor("", 0.099, 0), "master");
  assert.equal(pickVisitor("", 0.099, 0.999), "fisher");
  assert.equal(pickVisitor("", 0.1, 0), undefined);
});

test("o endereço pode pedir um visitante, mas só os que existem", () => {
  assert.equal(pickVisitor("?visitor=snowboarder", 0.9, 0), "snowboarder");
  assert.equal(pickVisitor("?visitor=../x", 0.9, 0), undefined);
});
