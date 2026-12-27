-- Só a pessoa liga, agente por agente. Quem já existe continua perguntando.
ALTER TABLE agents ADD COLUMN full_access INTEGER NOT NULL DEFAULT 0 CHECK (full_access IN (0, 1));
