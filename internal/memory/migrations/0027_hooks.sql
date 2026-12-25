-- Programas que a pessoa roda antes ou depois das ações dos agentes.
CREATE TABLE hooks (
    id         TEXT PRIMARY KEY,
    moment     TEXT NOT NULL,
    tool       TEXT NOT NULL,
    command    TEXT NOT NULL,
    created_at INTEGER NOT NULL
) STRICT;

-- A pessoa confia no conteúdo exato do arquivo de hooks de um projeto.
CREATE TABLE trusted_project_hooks (
    project_dir TEXT PRIMARY KEY,
    digest      TEXT NOT NULL
) STRICT;
