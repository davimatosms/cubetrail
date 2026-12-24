-- Arquivos enviados pela pessoa. Ficam aqui para sumirem junto com a conversa.
CREATE TABLE attachments (
    position   INTEGER PRIMARY KEY AUTOINCREMENT,
    id         TEXT NOT NULL UNIQUE,
    thread_id  TEXT NOT NULL REFERENCES threads (id) ON DELETE CASCADE,
    message_id TEXT NOT NULL DEFAULT '', -- mensagem ou item da fila, que têm o mesmo id. Vazio: ainda não enviado
    name       TEXT NOT NULL,
    media_type TEXT NOT NULL,
    size       INTEGER NOT NULL,
    created_at INTEGER NOT NULL,
    content    BLOB NOT NULL -- por último, para a leitura dos outros campos não passar por ele
) STRICT;

CREATE INDEX attachments_by_thread ON attachments (thread_id, message_id);
