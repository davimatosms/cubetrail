-- Mensagens escritas enquanto um agente trabalha. O id passa para a mensagem quando ela é entregue.
CREATE TABLE queued_messages (
    position   INTEGER PRIMARY KEY AUTOINCREMENT,
    id         TEXT NOT NULL UNIQUE,
    thread_id  TEXT NOT NULL REFERENCES threads (id) ON DELETE CASCADE,
    content    TEXT NOT NULL,
    steer      INTEGER NOT NULL DEFAULT 0 CHECK (steer IN (0, 1)), -- entra no trabalho em andamento
    created_at INTEGER NOT NULL
) STRICT;

CREATE INDEX queued_messages_by_thread ON queued_messages (thread_id, position);
