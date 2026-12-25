/** Um relatório em Markdown que os agentes mantêm atualizado. */
export interface ReportPage {
  id: string;
  title: string;
  content: string;
  agent_id: string;
  /** Vazios quando a conversa da última atualização foi apagada. */
  owner_id: string;
  thread_id: string;
  updated_at: string;
}
