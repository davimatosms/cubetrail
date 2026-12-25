-- Relatórios que os agentes mantêm atualizados. Ficam mesmo que a conversa seja apagada.
CREATE TABLE pages (
    id         TEXT PRIMARY KEY,
    title      TEXT NOT NULL,
    content    TEXT NOT NULL,
    agent_id   TEXT NOT NULL,
    thread_id  TEXT REFERENCES threads (id) ON DELETE SET NULL,
    updated_at INTEGER NOT NULL
);
