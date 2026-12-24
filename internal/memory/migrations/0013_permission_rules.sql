-- O que a pessoa decidiu de uma vez: permitir sempre ou nunca permitir.
CREATE TABLE permission_rules (
    id            TEXT PRIMARY KEY,
    agent_id      TEXT REFERENCES agents (id) ON DELETE CASCADE,           -- nulo: todos os agentes
    connection_id TEXT REFERENCES connections (id) ON DELETE CASCADE,      -- nulo: a regra é de comando
    pattern       TEXT NOT NULL,                                           -- comando, com * para qualquer texto, ou ação do app
    effect        TEXT NOT NULL CHECK (effect IN ('allow', 'deny')),
    created_at    INTEGER NOT NULL
) STRICT;

CREATE UNIQUE INDEX permission_rules_once ON permission_rules (coalesce(agent_id, ''), coalesce(connection_id, ''), pattern, effect);

-- A regra que "permitir sempre" cria. Vazio: este pedido só pode ser aprovado uma vez.
ALTER TABLE approvals ADD COLUMN rule_connection_id TEXT NOT NULL DEFAULT '';
ALTER TABLE approvals ADD COLUMN rule_pattern TEXT NOT NULL DEFAULT '';
