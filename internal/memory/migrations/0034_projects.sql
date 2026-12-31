-- Mais de um projeto. Cada conversa fica no projeto em que começou.
CREATE TABLE projects (
    id         TEXT PRIMARY KEY,
    dir        TEXT NOT NULL UNIQUE,
    memory     TEXT NOT NULL UNIQUE,                                 -- pasta da memória que os agentes dividem neste projeto
    hidden     INTEGER NOT NULL DEFAULT 0 CHECK (hidden IN (0, 1)),  -- removido da lista, sem perder as conversas
    created_at INTEGER NOT NULL
) STRICT;

-- O projeto que a pessoa já usava fica com a memória compartilhada que existe.
INSERT INTO projects (id, dir, memory, created_at)
SELECT lower(hex(randomblob(16))), json_extract(content, '$.project_dir'), '_shared', unixepoch() * 1000
FROM settings WHERE coalesce(json_extract(content, '$.project_dir'), '') <> '';

-- Uma cópia isolada pode ser de uma pasta usada antes.
INSERT INTO projects (id, dir, memory, created_at)
SELECT lower(hex(randomblob(16))), project_dir, project_dir, unixepoch() * 1000
FROM worktrees WHERE project_dir NOT IN (SELECT dir FROM projects) GROUP BY project_dir;
UPDATE projects SET memory = '_shared-' || id WHERE memory = dir;

ALTER TABLE threads ADD COLUMN project_id TEXT REFERENCES projects (id);
CREATE INDEX threads_by_project ON threads (project_id);
UPDATE threads SET project_id = coalesce(
    (SELECT p.id FROM worktrees w JOIN projects p ON p.dir = w.project_dir WHERE w.thread_id = threads.id),
    (SELECT id FROM projects WHERE memory = '_shared'));
UPDATE threads SET project_id = (SELECT parent.project_id FROM threads parent WHERE parent.id = threads.parent_id)
WHERE parent_id IS NOT NULL;

-- Vazio: todos os projetos. O que a pessoa proibiu continua proibido em todos.
ALTER TABLE permission_rules ADD COLUMN project_id TEXT REFERENCES projects (id);
UPDATE permission_rules SET project_id = (SELECT id FROM projects WHERE memory = '_shared') WHERE effect = 'allow';
DROP INDEX permission_rules_once;
CREATE UNIQUE INDEX permission_rules_once ON permission_rules (coalesce(project_id, ''), coalesce(agent_id, ''), coalesce(connection_id, ''), kind, pattern, effect);
