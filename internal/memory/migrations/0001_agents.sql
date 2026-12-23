-- Datas são milissegundos Unix em UTC, para ordenar e comparar sem ambiguidade.
CREATE TABLE agents (
    id             TEXT PRIMARY KEY,
    slug           TEXT NOT NULL UNIQUE,
    name           TEXT NOT NULL,
    role           TEXT NOT NULL,
    provider       TEXT NOT NULL DEFAULT '', -- vazio: usa o modelo padrão das configurações
    model          TEXT NOT NULL DEFAULT '',
    workspace_mode TEXT NOT NULL DEFAULT 'shared' CHECK (workspace_mode IN ('none', 'shared', 'worktree')),
    max_steps      INTEGER NOT NULL DEFAULT 8 CHECK (max_steps > 0),
    color          TEXT NOT NULL,
    accessory      TEXT NOT NULL,
    created_at     INTEGER NOT NULL
) STRICT;

CREATE TABLE agent_permissions (
    agent_id TEXT NOT NULL REFERENCES agents (id) ON DELETE CASCADE,
    action   TEXT NOT NULL,
    policy   TEXT NOT NULL CHECK (policy IN ('allow', 'ask')),
    PRIMARY KEY (agent_id, action)
) STRICT, WITHOUT ROWID;

-- A equipe inicial entra aqui, e não no código, para ser criada uma única vez:
-- se o usuário remover um agente, ele não volta.
INSERT INTO agents (id, slug, name, role, color, accessory, created_at) VALUES
    ('arquiteto', 'arquiteto', 'Arquiteto', 'Planeja a solução e divide o trabalho', 'violet', 'beret', unixepoch() * 1000),
    ('coder', 'coder', 'Coder', 'Escreve e altera o código', 'blue', 'headphones', unixepoch() * 1000 + 1),
    ('revisor', 'revisor', 'Revisor', 'Procura erros antes de você aprovar', 'teal', 'glasses', unixepoch() * 1000 + 2),
    ('devops', 'devops', 'DevOps', 'Roda testes, builds e publicações', 'pink', 'hardhat', unixepoch() * 1000 + 3);

INSERT INTO agent_permissions (agent_id, action, policy)
SELECT agents.id, defaults.action, defaults.policy
FROM agents
CROSS JOIN (
    SELECT 'read_files' AS action, 'allow' AS policy
    UNION ALL SELECT 'write_files', 'ask'
    UNION ALL SELECT 'run_commands', 'ask'
) AS defaults;
