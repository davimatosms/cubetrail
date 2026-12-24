-- No modo plano, os agentes da conversa só leem até a pessoa aprovar o plano.
ALTER TABLE threads ADD COLUMN plan_mode INTEGER NOT NULL DEFAULT 0;
-- O que a pessoa escreveu ao recusar um pedido.
ALTER TABLE approvals ADD COLUMN comment TEXT NOT NULL DEFAULT '';
