-- Conversa do outro lado de uma tarefa passada entre agentes. Sem chave estrangeira: o histórico
-- sobrevive à conversa apagada.
ALTER TABLE messages ADD COLUMN linked_thread_id TEXT NOT NULL DEFAULT '';
CREATE INDEX messages_by_linked_thread ON messages (linked_thread_id) WHERE linked_thread_id <> '';
