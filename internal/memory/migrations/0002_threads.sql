CREATE TABLE threads (
    id               TEXT PRIMARY KEY,
    agent_id         TEXT NOT NULL REFERENCES agents (id) ON DELETE CASCADE,
    title            TEXT NOT NULL,
    summary          TEXT NOT NULL DEFAULT '',
    summarized_until INTEGER NOT NULL DEFAULT 0, -- posição da última mensagem coberta pelo resumo
    created_at       INTEGER NOT NULL,
    updated_at       INTEGER NOT NULL
) STRICT;

CREATE INDEX threads_by_agent ON threads (agent_id, updated_at);

CREATE TABLE messages (
    position      INTEGER PRIMARY KEY AUTOINCREMENT, -- ordem estável, mesmo com horários iguais
    id            TEXT NOT NULL UNIQUE,
    thread_id     TEXT NOT NULL REFERENCES threads (id) ON DELETE CASCADE,
    role          TEXT NOT NULL CHECK (role IN ('user', 'agent', 'tool', 'event')),
    agent_id      TEXT NOT NULL DEFAULT '', -- sem chave estrangeira: o histórico sobrevive ao agente convidado
    content       TEXT NOT NULL,
    tool_calls    TEXT NOT NULL DEFAULT '[]',
    tool_call_id  TEXT NOT NULL DEFAULT '',
    status        TEXT NOT NULL CHECK (status IN ('complete', 'stopped', 'failed')),
    provider      TEXT NOT NULL DEFAULT '',
    model         TEXT NOT NULL DEFAULT '',
    tokens_in     INTEGER NOT NULL DEFAULT 0,
    tokens_out    INTEGER NOT NULL DEFAULT 0,
    cached_tokens INTEGER NOT NULL DEFAULT 0,
    created_at    INTEGER NOT NULL
) STRICT;

CREATE INDEX messages_by_thread ON messages (thread_id, position);
CREATE INDEX messages_by_date ON messages (created_at);
