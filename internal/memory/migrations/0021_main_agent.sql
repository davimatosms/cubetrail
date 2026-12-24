-- Limite de tokens por vez do agente principal, que só lê e sugere. Zero em uma tarefa comum.
ALTER TABLE scheduled_tasks ADD COLUMN suggest_tokens INTEGER NOT NULL DEFAULT 0 CHECK (suggest_tokens >= 0);
CREATE UNIQUE INDEX scheduled_tasks_main_agent ON scheduled_tasks ((suggest_tokens > 0)) WHERE suggest_tokens > 0;
