import type { DiffLine, DiffLineKind } from "../domain/fileChange";
import type { Workspace } from "../domain/workspace";

const MINUTE_IN_MS = 60_000;
const DAY_IN_MINUTES = 24 * 60;

function diffLine(kind: DiffLineKind, lineNumber: number, text: string): DiffLine {
  return { kind, lineNumber, text };
}

const GUARD_CHANGE_LINES: DiffLine[] = [
  diffLine("unchanged", 1, "package orchestrator"),
  diffLine("unchanged", 2, ""),
  diffLine("unchanged", 3, "// Guard impede que um agente fique em loop."),
  diffLine("unchanged", 4, "type Guard struct {"),
  diffLine("removed", 5, "    steps int"),
  diffLine("added", 5, "    steps    int"),
  diffLine("added", 6, "    maxSteps int"),
  diffLine("unchanged", 7, "}"),
  diffLine("unchanged", 8, ""),
  diffLine("added", 9, "func (g *Guard) Allow() bool {"),
  diffLine("added", 10, "    if g.steps >= g.maxSteps {"),
  diffLine("added", 11, "        return false"),
  diffLine("added", 12, "    }"),
  diffLine("added", 13, "    g.steps++"),
  diffLine("added", 14, "    return true"),
  diffLine("added", 15, "}"),
];

/** Dados de exemplo usados enquanto o backend não existe. As datas são relativas a `now`. */
export function createSampleWorkspace(now: Date): Workspace {
  const minutesAgo = (minutes: number) => new Date(now.getTime() - minutes * MINUTE_IN_MS);

  return {
    agents: [
      { id: "arquiteto", name: "Arquiteto", role: "Planeja a solução e divide o trabalho", color: "violet", accessory: "beret" },
      { id: "coder", name: "Coder", role: "Escreve e altera o código", color: "blue", accessory: "headphones" },
      { id: "revisor", name: "Revisor", role: "Procura erros antes de você aprovar", color: "teal", accessory: "glasses" },
      { id: "devops", name: "DevOps", role: "Roda testes, builds e publicações", color: "pink", accessory: "hardhat" },
    ],
    conversations: [
      {
        agentId: "arquiteto",
        timeline: [
          { id: "arq-1", type: "message", author: "user", text: "Como evitamos que um agente fique em loop?", createdAt: minutesAgo(7) },
          { id: "arq-2", type: "message", author: "agent", text: "Com um limite de passos por turno. O Coder pode fazer isso no guard.go.", createdAt: minutesAgo(6) },
          { id: "arq-3", type: "event", text: "Passou a tarefa ao Coder", createdAt: minutesAgo(5) },
        ],
      },
      {
        agentId: "coder",
        timeline: [
          { id: "cod-1", type: "message", author: "user", text: "O streaming do Ollama já está pronto?", createdAt: minutesAgo(8) },
          { id: "cod-2", type: "message", author: "agent", text: "Está. Os testes passaram e já deixei salvo.", createdAt: minutesAgo(8) },
          { id: "cod-3", type: "event", text: "Arquiteto passou uma tarefa para o Coder", createdAt: minutesAgo(5) },
          { id: "cod-4", type: "message", author: "user", text: "Um agente não pode ficar em loop chamando ferramentas. Limita em 8 passos.", createdAt: minutesAgo(4) },
          { id: "cod-5", type: "message", author: "agent", text: "Certo. Vou ler o loop principal primeiro.", createdAt: minutesAgo(4) },
          { id: "cod-6", type: "toolActivity", text: "Leu o runner.go", createdAt: minutesAgo(3) },
          { id: "cod-7", type: "message", author: "agent", text: "O lugar certo é o guard.go, que roda antes de cada chamada ao modelo. A mudança está aberta ao lado.", createdAt: minutesAgo(2) },
          {
            id: "cod-8",
            type: "approval",
            question: "Posso alterar o guard.go?",
            status: "pending",
            fileChange: { path: "internal/orchestrator/guard.go", lines: GUARD_CHANGE_LINES },
            createdAt: minutesAgo(1),
          },
        ],
      },
      {
        agentId: "revisor",
        timeline: [{ id: "rev-1", type: "message", author: "agent", text: "Revisei o código novo. Nada para corrigir.", createdAt: minutesAgo(300) }],
      },
      {
        agentId: "devops",
        timeline: [{ id: "dev-1", type: "message", author: "agent", text: "Todos os testes passaram.", createdAt: minutesAgo(DAY_IN_MINUTES) }],
      },
    ],
  };
}
