// Mockups dos agentes de pesquisa, marketing e dados.
// Uso: (cd web && npm run build) && node design/telas/do-app/gerar.mjs "" ../agentes/
import { readFileSync } from "node:fs";
import { inicio, semTime } from "../do-app/dados.mjs";

const atuais = JSON.parse(readFileSync(new URL("../do-app/catalogo.json", import.meta.url))).templates;
const novo = (id, name, role, color, accessory) => ({ id, name, role, color, accessory, group: "Research and everyday", instructions: "" });
const templates = [
  ...atuais.filter(({ id }) => id !== "personal").map((modelo) => ({ ...modelo, group: "Development" })),
  novo("researcher", "Researcher", "Reads, compares and cites sources", "lime", "gradcap"),
  novo("marketing", "Marketing", "Plans campaigns and writes posts", "red", "megaphone"),
  novo("analyst", "Data analyst", "Explains the numbers in your data", "blue", "visor"),
  ...atuais.filter(({ id }) => id === "personal").map((modelo) => ({ ...modelo, group: "Research and everyday" })),
];
const modelos = { "/agents/templates": { templates } }, continuar = ["clica", "Continue"];

export const CENAS = [
  ["agents-1-new-agent", "/new-agent", modelos, [["inteira"]]],
  ["agents-2-first-use", "/welcome", { ...inicio, ...semTime, ...modelos }, [continuar, continuar]],
];
