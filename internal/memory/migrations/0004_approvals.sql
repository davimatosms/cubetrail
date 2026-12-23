CREATE TABLE approvals (
    id           TEXT PRIMARY KEY,
    thread_id    TEXT NOT NULL REFERENCES threads (id) ON DELETE CASCADE,
    agent_id     TEXT NOT NULL,
    tool_call_id TEXT NOT NULL,
    tool_name    TEXT NOT NULL,
    title        TEXT NOT NULL,
    details      TEXT NOT NULL, -- JSON mostrado ao usuário, como o diff
    status       TEXT NOT NULL CHECK (status IN ('pending', 'approved', 'rejected', 'expired')),
    created_at   INTEGER NOT NULL,
    decided_at   INTEGER NOT NULL DEFAULT 0
) STRICT;

CREATE INDEX approvals_by_status ON approvals (status, created_at);
CREATE INDEX approvals_by_thread ON approvals (thread_id, created_at);
