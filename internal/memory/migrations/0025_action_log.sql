-- O que os agentes fizeram e quem permitiu. Sem chave estrangeira: fica quando a conversa ou o agente é apagado.
CREATE TABLE action_log (
    position   INTEGER PRIMARY KEY AUTOINCREMENT,
    at         INTEGER NOT NULL,
    agent_id   TEXT NOT NULL,
    agent_name TEXT NOT NULL,
    thread_id  TEXT NOT NULL,
    tool       TEXT NOT NULL,
    title      TEXT NOT NULL,
    target     TEXT NOT NULL,
    decision   TEXT NOT NULL,
    rule       TEXT NOT NULL,
    outcome    TEXT NOT NULL
) STRICT;

CREATE INDEX action_log_by_date ON action_log (at);
