-- Sem credenciais aqui: elas ficam no cofre do sistema.
CREATE TABLE connections (
    id               TEXT PRIMARY KEY,
    slug             TEXT NOT NULL UNIQUE,
    name             TEXT NOT NULL,
    url              TEXT NOT NULL,
    trusts_read_only INTEGER NOT NULL CHECK (trusts_read_only IN (0, 1)),
    tools            TEXT NOT NULL, -- JSON com as ferramentas que o app informou
    created_at       INTEGER NOT NULL
) STRICT;

CREATE TABLE agent_connections (
    agent_id      TEXT NOT NULL REFERENCES agents (id) ON DELETE CASCADE,
    connection_id TEXT NOT NULL REFERENCES connections (id) ON DELETE CASCADE,
    PRIMARY KEY (agent_id, connection_id)
) STRICT, WITHOUT ROWID;

CREATE INDEX agent_connections_by_connection ON agent_connections (connection_id);
