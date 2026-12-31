-- Como cada arquivo era antes de uma resposta, para a pessoa poder desfazer. Uma linha por arquivo:
-- a segunda mudança na mesma resposta só atualiza o depois.
CREATE TABLE file_changes (
    id          INTEGER PRIMARY KEY,
    thread_id   TEXT NOT NULL REFERENCES threads (id) ON DELETE CASCADE,
    answer_id   TEXT NOT NULL REFERENCES messages (id) ON DELETE CASCADE, -- a mensagem que a resposta atende
    dir         TEXT NOT NULL,
    path        TEXT NOT NULL,
    before_hash TEXT NOT NULL, -- vazio: o arquivo não existia
    after_hash  TEXT NOT NULL,
    content     BLOB,          -- como era antes
    mode        INTEGER NOT NULL,
    has_copy    INTEGER NOT NULL, -- 0: grande demais, ou pode ter um segredo
    interrupted INTEGER NOT NULL DEFAULT 0, -- 1: outra coisa mudou o arquivo no meio da resposta
    outcome     TEXT NOT NULL DEFAULT '' CHECK (outcome IN ('', 'restored', 'kept')),
    UNIQUE (answer_id, dir, path)
) STRICT;
CREATE INDEX file_changes_by_thread ON file_changes (thread_id);
