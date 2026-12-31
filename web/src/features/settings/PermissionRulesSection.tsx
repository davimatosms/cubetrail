import { useState, type FormEvent } from "react";
import { useAgents } from "../../api/conversations";
import { useCreatePermissionRule, useDeletePermissionRule, usePermissionRules } from "../../api/permissionRules";
import { useProjects } from "../../api/projects";
import { findProjectName } from "../../domain/project";
import { describeRule, type RuleEffect } from "../../domain/permissionRule";
import { ErrorNotice } from "../../shared/feedback/Notice";
import { Button } from "../../shared/ui/Button";
import { CardRow, CardSection } from "../../shared/ui/Card";
import { Select } from "../../shared/ui/Select";

/** O que a pessoa decidiu de uma vez, inclusive pelo "Always allow" de um pedido. */
export function PermissionRulesSection() {
  const { data: rules = [], error } = usePermissionRules();
  const { data: agents = [] } = useAgents();
  const { data: projects = [] } = useProjects();
  const nameProject = (projectId: string) => {
    const project = projects.find(({ id }) => id === projectId);
    return project && findProjectName(project);
  };
  const deleteRule = useDeletePermissionRule();

  return (
    <CardSection
      title="Permission rules"
      note="Never wins over allow. Common delete commands, such as rm, administrator commands and git push always ask, unless the agent has full access. Use * for any text. Agents never reach your internal network, even with a rule. Searching the web uses your Claude or ChatGPT plan."
    >
      {rules.map((rule) => (
        <CardRow
          key={rule.id}
          title={<code className="font-mono text-detail">{rule.pattern}</code>}
          description={describeRule(rule, agents.find(({ id }) => id === rule.agent_id)?.name, nameProject(rule.project_id))}
        >
          <span className={`text-detail font-semibold ${rule.effect === "allow" ? "text-success" : "text-danger"}`}>{rule.effect === "allow" ? "Allow" : "Never"}</span>
          <Button variant="secondary" aria-label={`Remove rule ${rule.pattern}`} disabled={deleteRule.isPending} onClick={() => deleteRule.mutate(rule.id)}>
            Remove
          </Button>
        </CardRow>
      ))}
      <NewRuleForm agents={agents} />
      {(error ?? deleteRule.error) && <ErrorNotice error={error ?? deleteRule.error} />}
    </CardSection>
  );
}

function NewRuleForm({ agents }: { agents: { id: string; name: string }[] }) {
  const createRule = useCreatePermissionRule();
  const [effect, setEffect] = useState<RuleEffect>("deny");
  const [kind, setKind] = useState<"" | "site">("");
  const [agentId, setAgentId] = useState("");
  const [pattern, setPattern] = useState("");

  function handleSubmit(event: FormEvent) {
    event.preventDefault();
    createRule.mutate({ agent_id: agentId, kind, pattern: pattern.trim(), effect }, { onSuccess: () => setPattern("") });
  }

  return (
    <form onSubmit={handleSubmit} className="py-3">
      <div className="flex flex-wrap gap-2">
        <Select aria-label="What the rule does" className="w-28" value={effect} onChange={(event) => setEffect(event.target.value as RuleEffect)}>
          <option value="deny">Never</option>
          <option value="allow">Allow</option>
        </Select>
        <Select aria-label="What the rule covers" className="w-32" value={kind} onChange={(event) => setKind(event.target.value as "" | "site")}>
          <option value="">Command</option>
          <option value="site">Site</option>
        </Select>
        <Select aria-label="Who the rule covers" className="w-40" value={agentId} onChange={(event) => setAgentId(event.target.value)}>
          <option value="">Every agent</option>
          {agents.map(({ id, name }) => (
            <option key={id} value={id}>
              {name}
            </option>
          ))}
        </Select>
        <input
          aria-label={kind === "site" ? "Site" : "Command"}
          value={pattern}
          onChange={(event) => setPattern(event.target.value)}
          placeholder={kind === "site" ? "*.example.com" : "npm run *"}
          spellCheck={false}
          className="h-10 min-w-0 flex-1 basis-24 rounded-field border border-line bg-canvas px-4 font-mono text-detail outline-none placeholder:text-ink-muted focus-visible:border-ink"
        />
        <Button type="submit" variant="secondary" disabled={pattern.trim() === "" || createRule.isPending}>
          Add
        </Button>
      </div>
      {createRule.error && (
        <div className="mt-3">
          <ErrorNotice error={createRule.error} />
        </div>
      )}
    </form>
  );
}
