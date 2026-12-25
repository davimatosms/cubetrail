-- Celulares que a pessoa pareou. Só o resumo do código de acesso fica guardado.
CREATE TABLE phones (
    id         TEXT PRIMARY KEY,
    name       TEXT NOT NULL,
    token_hash TEXT NOT NULL UNIQUE,
    created_at INTEGER NOT NULL
) STRICT;
