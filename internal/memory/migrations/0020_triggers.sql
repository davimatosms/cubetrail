-- Uma tarefa com gatilho consulta no horário do cron e só começa se algo mudou.
ALTER TABLE scheduled_tasks ADD COLUMN trigger_on TEXT NOT NULL DEFAULT '';    -- JSON. Vazio quando começa pelo horário.
ALTER TABLE scheduled_tasks ADD COLUMN trigger_state TEXT NOT NULL DEFAULT ''; -- Resumo do que foi visto na última consulta.
ALTER TABLE scheduled_tasks ADD COLUMN trigger_error TEXT NOT NULL DEFAULT ''; -- Por que a última consulta falhou.
