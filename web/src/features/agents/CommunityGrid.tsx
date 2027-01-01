import { useState } from "react";
import { useImportAgent } from "../../api/agentFiles";
import { useCommunityAgents, type CommunityAgent, type SharedAgent } from "../../api/community";
import type { Agent } from "../../domain/agent";
import { ErrorNotice } from "../../shared/feedback/Notice";
import { AgentAvatar } from "../../shared/penguin3d/AgentAvatar";
import { Button } from "../../shared/ui/Button";
import { ConfirmDialog } from "../../shared/ui/ConfirmDialog";
import { FileText } from "./ImportAgent";

export function CommunityGrid({ onAdded }: { onAdded: (agent: Agent) => void }) {
  const agents = useCommunityAgents();
  const importAgent = useImportAgent();
  const [chosen, setChosen] = useState<CommunityAgent>();

  function close() {
    importAgent.reset();
    setChosen(undefined);
  }

  function add(agent: CommunityAgent) {
    // O servidor recusa campos que não são do arquivo de um agente.
    const file: SharedAgent & Partial<CommunityAgent> = { ...agent };
    delete file.id;
    delete file.author;
    importAgent.mutate(file, { onSuccess: onAdded });
  }

  if (agents.error) {
    return (
      <div className="flex flex-col items-start gap-4">
        <ErrorNotice error={agents.error} />
        <Button variant="secondary" disabled={agents.isFetching} onClick={() => void agents.refetch()}>
          Try again
        </Button>
      </div>
    );
  }
  if (!agents.data) return <p role="status" className="text-ink-muted">Loading the community…</p>;
  if (agents.data.length === 0) return <p className="text-ink-muted">No agents yet. Share one of yours from its settings.</p>;
  return (
    <>
      <ul className="grid grid-cols-[repeat(auto-fill,minmax(280px,1fr))] gap-5">
        {agents.data.map((agent) => (
          <li key={agent.id} className="flex flex-col rounded-card border border-line bg-card p-5">
            <div className="flex items-center gap-4">
              <AgentAvatar agent={agent} size={72} />
              <div className="min-w-0">
                <h2 className="text-title font-semibold wrap-anywhere">{agent.name}</h2>
                <p className="mt-0.5 text-detail text-ink-muted wrap-anywhere">by {agent.author}</p>
              </div>
            </div>
            <p className="mt-4 mb-5 text-body text-ink-muted">{agent.role}</p>
            <Button variant="secondary" className="mt-auto w-full" aria-label={`Add ${agent.name} to team`} onClick={() => setChosen(agent)}>
              Add to team
            </Button>
          </li>
        ))}
      </ul>
      {chosen && (
        <ConfirmDialog title={`Add ${chosen.name} to your team?`} confirmLabel="Add to team" isDanger={false} isWorking={importAgent.isPending} error={importAgent.error} onConfirm={() => add(chosen)} onClose={close}>
          <AgentSummary agent={chosen} detail={`by ${chosen.author}`} />
          <p className="mt-4">It will follow the text below. You can change it later. It starts by asking before it changes files or runs commands.</p>
          <AgentTexts agent={chosen} />
          <p className="mt-4">This agent was made by another person, not by CubeTrail. You decide whether to use it, and you are responsible for what it does.</p>
        </ConfirmDialog>
      )}
    </>
  );
}

export function AgentSummary({ agent, detail }: { agent: SharedAgent; detail: string }) {
  return (
    <div className="flex items-center gap-4">
      <AgentAvatar agent={agent} size={72} />
      <div className="min-w-0">
        <p className="font-semibold text-ink wrap-anywhere">{agent.role}</p>
        <p className="mt-0.5 text-detail wrap-anywhere">{detail}</p>
      </div>
    </div>
  );
}

export function AgentTexts({ agent }: { agent: SharedAgent }) {
  return (
    <>
      <FileText title="Instructions" text={agent.instructions || "None"} />
      {agent.skills.map((skill) => (
        <FileText key={skill.name} title={`Skill: ${skill.name}`} text={`${skill.description}\n\n${skill.steps}`} />
      ))}
    </>
  );
}
