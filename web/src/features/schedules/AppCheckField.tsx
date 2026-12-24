import { Link } from "react-router";
import { useConnections } from "../../api/connections";
import { ROUTES } from "../../routes";
import { Select } from "../../shared/ui/Select";
import { TextField } from "../../shared/ui/TextField";
import { GITHUB_EVENTS, type AppCheck } from "./appCheck";

interface AppCheckFieldProps {
  agentId: string;
  value: AppCheck;
  onChange: (value: AppCheck) => void;
}

/** Só oferece o que o agente pode ler sem perguntar, porque ninguém está lá para aprovar. */
export function AppCheckField({ agentId, value, onChange }: AppCheckFieldProps) {
  const { data: connections = [] } = useConnections();
  const readable = connections.filter(({ trusts_read_only, agent_ids, tools }) => trusts_read_only && agent_ids.includes(agentId) && tools.some(({ read_only }) => read_only));
  const tools = readable.find(({ id }) => id === value.connectionId)?.tools.filter(({ read_only }) => read_only) ?? [];
  const isGitHubEvent = value.tool in GITHUB_EVENTS && !value.options;

  if (readable.length === 0) {
    return (
      <p className="text-[13px] text-ink-muted">
        This agent has no app it can read without asking. Connect one in{" "}
        <Link to={ROUTES.plugins} className="underline underline-offset-2 hover:text-ink">
          Plugins
        </Link>
        .
      </p>
    );
  }
  return (
    <>
      <label className="flex flex-col gap-2 font-medium">
        App
        <Select value={value.connectionId} onChange={(event) => onChange({ connectionId: event.target.value, tool: "", repository: "", options: "" })} className="w-full font-normal">
          <option value="">Choose an app</option>
          {readable.map(({ id, name }) => (
            <option key={id} value={id}>
              {name}
            </option>
          ))}
        </Select>
      </label>
      {tools.length > 0 && (
        <label className="flex flex-col gap-2 font-medium">
          What to check
          <Select value={value.tool} onChange={(event) => onChange({ ...value, tool: event.target.value, options: "" })} className="w-full font-normal">
            <option value="">Choose what to check</option>
            {tools.map(({ name }) => (
              <option key={name} value={name}>
                {GITHUB_EVENTS[name] ?? name}
              </option>
            ))}
          </Select>
        </label>
      )}
      {value.tool && isGitHubEvent && <TextField label="Repository" placeholder="owner/name" value={value.repository} onChange={(event) => onChange({ ...value, repository: event.target.value })} />}
      {value.tool && !isGitHubEvent && <TextField label="Options in JSON" placeholder='{"query": "is:unread"}' value={value.options} onChange={(event) => onChange({ ...value, options: event.target.value })} />}
    </>
  );
}
