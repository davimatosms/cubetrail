// Mockups da comunidade de agentes. Os agentes e os autores são exemplos.
// Uso: (cd web && npx vite build) && node design/telas/do-app/gerar.mjs "" ../comunidade/
const um = (id, name, role, color, accessory, author, instructions = "", skills = []) => ({ id, name, role, color, accessory, author, instructions, skills });
const instrucoes = `You study the market and explain what you see. You never place orders.

- Say the source, the date and the time of every price.
- Explain the risk before the opportunity.
- When data is missing or late, say so. Never guess a price.
- Keep a journal with each idea, the reason and the result.
- You don't give financial advice. The decision is always the user's.`;
const diario = { name: "trade-journal", description: "Writes down each trade idea and how it ended.", steps: "1. Ask for the asset, the reason and the limit.\n2. Save it in journal.md with the date.\n3. When it ends, write the result and what was learned." };
const agents = [
  um("tradebot", "Tradebot", "Studies the market and keeps a trade journal", "teal", "visor", "example-user-1", instrucoes, [diario]),
  um("teacher", "Study buddy", "Explains a subject and quizzes you on it", "violet", "gradcap", "example-user-2"),
  um("writer", "Newsletter editor", "Turns your notes into a weekly newsletter", "pink", "beret", "example-user-3"),
  um("security", "Security checker", "Looks for weak spots in your code", "red", "hardhat", "example-user-4"),
  um("podcast", "Podcast producer", "Plans episodes and writes the show notes", "lime", "headphones", "example-user-5"),
  um("recipes", "Meal planner", "Plans the week and the shopping list", "ice", "bowtie", "example-user-6"),
];
const comunidade = { "/community/agents": { agents } }, abre = ["clica", "Community", "main"];

const ajustes = { "/agents/architect/soul": { content: "" }, "/agents/architect/memory": { content: "" }, "/connections": { connections: [] } };

export const CENAS = [
  ["community-1-browse", "/new-agent", comunidade, [abre]],
  ["community-2-add", "/new-agent", comunidade, [abre, ["clica", "Add Tradebot"]]],
  ["community-3-share", "/agents/architect/edit", { ...ajustes, "/agents/architect/share": { agent: { ...agents[0] }, has_secret: false, submission: { url: "" } } }, [["clica", "Share to community"], ["espera", 900]]],
  ["community-4-empty", "/new-agent", { "/community/agents": { agents: [] } }, [abre]],
];
