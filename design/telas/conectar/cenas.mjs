// Mockups de conectar apps com um clique. O código é um exemplo.
// Uso: (cd web && npx vite build) && node design/telas/do-app/gerar.mjs "" ../conectar/
import { readFileSync } from "node:fs";

const { apps } = JSON.parse(readFileSync(new URL("../do-app/catalogo.json", import.meta.url)));
const passos = [
  "Open Google Cloud and create a project. It is free.",
  "Turn on Google Calendar and its MCP server in that project.",
  "Create an OAuth client of the type Desktop app and mark it for use by an AI agent.",
  "Copy the Client ID and the Client secret, and paste them below.",
];
const catalogo = apps.map((app) => (app.name === "GitHub" ? { ...app, access: ["code"] } : app.name === "Google Calendar" ? { ...app, note: "Google asks each person to create their own access. You do this once.", steps: passos } : app));
const base = { "/connections/catalog": { apps: catalogo }, "/connections": { connections: [] } };
const github = { ...base, "/connections/login": { in_progress: true, name: "GitHub", code: { text: "WDJB-MJHT", url: "#" } } };
const ligado = { id: "GitHub", name: "GitHub", url: apps.find(({ name }) => name === "GitHub").url, trusts_read_only: false, agent_ids: ["coder", "reviewer"], tools: [["search_code", "Search code"], ["get_file_contents", "Read a file"], ["list_issues", "List issues"], ["create_pull_request", "Open a pull request"]].map(([name, description], i) => ({ name, description, read_only: i < 3 })) };

export const CENAS = [
  ["connect-1-apps", "/plugins", { ...base, "/connections": { connections: [{ ...ligado, id: "Notion", name: "Notion", url: apps.find(({ name }) => name === "Notion").url }] } }, [["inteira"]]],
  ["connect-2-github-code", "/plugins", github],
  ["connect-3-github-waiting", "/plugins", github, [["clica", "Copy code and open GitHub", "dialog"]]],
  ["connect-4-github-done", "/plugins", { ...base, "/connections": { connections: [ligado] } }, [["clica", "Manage GitHub"]]],
  ["connect-5-google-steps", "/plugins", base, [["clica", "See the steps for Google Calendar"], ["espera", 500]]],
];
