-- Como a pessoa organiza a equipe na lateral.
ALTER TABLE agents ADD COLUMN pinned INTEGER NOT NULL DEFAULT 0 CHECK (pinned IN (0, 1));
ALTER TABLE agents ADD COLUMN hidden INTEGER NOT NULL DEFAULT 0 CHECK (hidden IN (0, 1));

-- Quando a pessoa abriu o agente pela última vez. O que chegou depois é novo.
ALTER TABLE agents ADD COLUMN seen_at INTEGER NOT NULL DEFAULT 0;
UPDATE agents SET seen_at = unixepoch() * 1000;
