CREATE TABLE scheduled_runs (
    id            TEXT PRIMARY KEY,
    task_id       TEXT NOT NULL REFERENCES scheduled_tasks (id) ON DELETE CASCADE,
    scheduled_for INTEGER NOT NULL,
    status        TEXT NOT NULL CHECK (status IN ('running', 'done', 'failed', 'interrupted')),
    error         TEXT NOT NULL,
    started_at    INTEGER NOT NULL,
    finished_at   INTEGER,
    UNIQUE (task_id, scheduled_for) -- Impede rodar o mesmo horário duas vezes.
) STRICT;

-- Impede duas execuções da mesma tarefa ao mesmo tempo.
CREATE UNIQUE INDEX scheduled_runs_active ON scheduled_runs (task_id) WHERE status = 'running';
