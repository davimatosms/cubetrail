-- Uma subtarefa é uma conversa que pertence a outra e não aparece nas listas.
ALTER TABLE threads ADD COLUMN parent_id TEXT REFERENCES threads (id) ON DELETE CASCADE;
CREATE INDEX threads_by_parent ON threads (parent_id);
