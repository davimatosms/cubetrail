-- Skills começam ligadas para todos, então só guardamos onde a pessoa desligou. O conteúdo fica em arquivos.
CREATE TABLE disabled_skills (
    agent_id TEXT NOT NULL REFERENCES agents (id) ON DELETE CASCADE,
    skill    TEXT NOT NULL, -- nome, igual para as da pessoa e as do projeto
    PRIMARY KEY (agent_id, skill)
) STRICT, WITHOUT ROWID;
