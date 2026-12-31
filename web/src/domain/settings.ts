import type { ModelChoice } from "./models";

export interface NotificationSettings {
  needs_approval: boolean;
  failure: boolean;
  schedule_done: boolean;
}

export interface Settings {
  project_dir: string;
  simple_model: ModelChoice;
  complex_model: ModelChoice;
  /** Vazio desliga o revisor automático. */
  reviewer_model: ModelChoice;
  max_steps: number;
  turn_token_budget: number;
  tool_output_limit: number;
  notifications: NotificationSettings;
  animations: boolean;
  /** No app do Mac, mostra em volta da câmera quem está trabalhando. */
  island: boolean;
  /** No app do Mac, abre o campo por cima de qualquer app. */
  shortcut_on: boolean;
  shortcut: string;
  onboarding_done: boolean;
}
