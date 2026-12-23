CREATE TABLE scheduled_tasks (
    id          TEXT PRIMARY KEY,
    thread_id   TEXT NOT NULL REFERENCES threads (id) ON DELETE CASCADE, -- Onde a resposta aparece.
    title       TEXT NOT NULL,
    prompt      TEXT NOT NULL,
    cron        TEXT NOT NULL,
    timezone    TEXT NOT NULL,
    enabled     INTEGER NOT NULL CHECK (enabled IN (0, 1)),
    next_run_at INTEGER, -- Vazio quando pausada.
    created_at  INTEGER NOT NULL,
    CHECK (enabled = (next_run_at IS NOT NULL))
) STRICT;

CREATE INDEX scheduled_tasks_by_thread ON scheduled_tasks (thread_id);
CREATE INDEX scheduled_tasks_by_next_run ON scheduled_tasks (next_run_at) WHERE next_run_at IS NOT NULL;
