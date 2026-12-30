// Avatares em 3D, desenhados a partir do app.
// Uso: node design/telas/do-app/gerar.mjs "" ../avatar/
import { CENAS as DO_APP } from "../do-app/dados.mjs";

const TELAS = { "01-conversation": "avatar-4-conversation", "26-task-3-returned": "avatar-5-task-between-agents", "05-activity": "avatar-6-activity", "04-new-agent-1-template": "avatar-7-new-agent" };
export const CENAS = DO_APP.filter(([nome]) => TELAS[nome]).map(([nome, ...resto]) => [TELAS[nome], ...resto]);
