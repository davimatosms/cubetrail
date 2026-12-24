-- Regras também para sites que os agentes leem e para a pesquisa na web. Vazio: comando ou ação de app.
ALTER TABLE permission_rules ADD COLUMN kind TEXT NOT NULL DEFAULT '' CHECK (kind IN ('', 'site', 'search'));
DROP INDEX permission_rules_once;
CREATE UNIQUE INDEX permission_rules_once ON permission_rules (coalesce(agent_id, ''), coalesce(connection_id, ''), kind, pattern, effect);
ALTER TABLE approvals ADD COLUMN rule_kind TEXT NOT NULL DEFAULT '';
