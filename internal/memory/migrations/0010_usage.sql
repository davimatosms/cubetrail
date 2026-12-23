-- O consumo sobrevive à conversa e ao agente que o gerou.
CREATE TABLE usage (
    id            INTEGER PRIMARY KEY,
    agent_id      TEXT NOT NULL,
    provider      TEXT NOT NULL,
    model         TEXT NOT NULL,
    tokens_in     INTEGER NOT NULL,
    tokens_out    INTEGER NOT NULL,
    cached_tokens INTEGER NOT NULL,
    created_at    INTEGER NOT NULL
) STRICT;

CREATE INDEX usage_by_date ON usage (created_at);

INSERT INTO usage (agent_id, provider, model, tokens_in, tokens_out, cached_tokens, created_at)
SELECT agent_id, provider, model, tokens_in, tokens_out, cached_tokens, created_at
FROM messages WHERE tokens_in + tokens_out > 0;

CREATE TRIGGER messages_record_usage AFTER INSERT ON messages WHEN NEW.tokens_in + NEW.tokens_out > 0
BEGIN
    INSERT INTO usage (agent_id, provider, model, tokens_in, tokens_out, cached_tokens, created_at)
    VALUES (NEW.agent_id, NEW.provider, NEW.model, NEW.tokens_in, NEW.tokens_out, NEW.cached_tokens, NEW.created_at);
END;
