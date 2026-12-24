-- Índice da busca. Só o que a pessoa e os agentes disseram: resultado de ferramenta não entra.
-- O texto continua em messages, e as mensagens nunca são alteradas depois de salvas.
CREATE VIRTUAL TABLE message_search USING fts5 (content, content = 'messages', content_rowid = 'position', tokenize = 'unicode61 remove_diacritics 2');

INSERT INTO message_search (rowid, content) SELECT position, content FROM messages WHERE role IN ('user', 'agent');

CREATE TRIGGER message_search_insert AFTER INSERT ON messages WHEN new.role IN ('user', 'agent') BEGIN
    INSERT INTO message_search (rowid, content) VALUES (new.position, new.content);
END;

CREATE TRIGGER message_search_delete AFTER DELETE ON messages WHEN old.role IN ('user', 'agent') BEGIN
    INSERT INTO message_search (message_search, rowid, content) VALUES ('delete', old.position, old.content);
END;
