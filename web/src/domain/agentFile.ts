import type { SkillText } from "./skill";

/** Um agente levado de outro computador. O servidor confere tudo de novo ao importar. */
export interface AgentFile {
  name: string;
  role: string;
  instructions: string;
  skills: SkillText[];
}

/** Devolve undefined quando o texto não é um arquivo de agente. */
export function parseAgentFile(text: string): AgentFile | undefined {
  let file: unknown;
  try {
    file = JSON.parse(text);
  } catch {
    return undefined;
  }
  return isAgentFile(file) ? file : undefined;
}

function isAgentFile(file: unknown): file is AgentFile {
  if (!hasTexts(file, ["name", "role", "instructions"]) || !("cubetrail_agent" in file) || !("skills" in file)) return false;
  return Array.isArray(file.skills) && file.skills.every((skill) => hasTexts(skill, ["name", "description", "steps"]));
}

function hasTexts(value: unknown, fields: string[]): value is object {
  return typeof value === "object" && value !== null && fields.every((field) => typeof (value as Record<string, unknown>)[field] === "string");
}
