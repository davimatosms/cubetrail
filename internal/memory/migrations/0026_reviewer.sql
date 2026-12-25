-- O que o revisor automático achou estranho, para a pessoa ler antes de decidir.
ALTER TABLE approvals ADD COLUMN concern TEXT NOT NULL DEFAULT '';
