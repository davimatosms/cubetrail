-- Sem ON DELETE CASCADE de propósito: a conversa só pode ser apagada depois que a
-- pasta isolada dela for removida, para nenhum trabalho ficar perdido no disco.
CREATE TABLE worktrees (
    thread_id   TEXT PRIMARY KEY REFERENCES threads (id),
    project_dir TEXT NOT NULL,
    subdir      TEXT NOT NULL, -- pasta do projeto dentro do repositório
    branch      TEXT NOT NULL,
    created_at  INTEGER NOT NULL
) STRICT;
