-- As peças do pinguim, em JSON. Vazio: o agente continua com o acessório que já tinha.
ALTER TABLE agents ADD COLUMN look TEXT CHECK (look IS NULL OR json_valid(look));
