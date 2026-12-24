/** Passo a passo que o agente lê quando a tarefa pede. */
export interface Skill {
  name: string;
  /** Quando usar. */
  description: string;
  steps: string;
  /** Pasta do projeto de onde veio. Vazio nas da pessoa, as únicas que a tela altera. */
  origin: string;
  agent_ids: string[];
}

export type SkillText = Pick<Skill, "name" | "description" | "steps">;
