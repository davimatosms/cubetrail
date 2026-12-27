-- Tarefa repassada cujo resultado ainda não voltou para quem pediu. Fica no banco para valer
-- também depois de uma falha ou de fechar o app.
CREATE TABLE pending_tasks (
    thread_id      TEXT PRIMARY KEY REFERENCES threads(id) ON DELETE CASCADE,
    from_thread_id TEXT NOT NULL REFERENCES threads(id) ON DELETE CASCADE,
    author_id      TEXT NOT NULL REFERENCES agents(id) ON DELETE CASCADE
);
CREATE INDEX pending_tasks_from ON pending_tasks(from_thread_id);
