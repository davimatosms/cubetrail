import { useRef, useState } from "react";
import { useImportAgent } from "../../api/agentFiles";
import type { Agent } from "../../domain/agent";
import { parseAgentFile, type AgentFile } from "../../domain/agentFile";
import { revealHiddenCharacters } from "../../domain/fileChange";
import type { Skill } from "../../domain/skill";
import { Button } from "../../shared/ui/Button";
import { ConfirmDialog } from "../../shared/ui/ConfirmDialog";

interface ImportAgentProps {
  skills: Skill[];
  onImported: (agent: Agent) => void;
}

/** O arquivo pode vir de um desconhecido, por isso a pessoa lê tudo antes de criar o agente. */
export function ImportAgent({ skills, onImported }: ImportAgentProps) {
  const input = useRef<HTMLInputElement>(null);
  const [file, setFile] = useState<AgentFile>();
  const [isInvalid, setIsInvalid] = useState(false);
  const importAgent = useImportAgent();

  async function read(chosen: File | undefined) {
    if (!chosen) return;
    const parsed = parseAgentFile(await chosen.text());
    importAgent.reset();
    setIsInvalid(!parsed);
    setFile(parsed);
  }

  return (
    <>
      <input
        ref={input}
        type="file"
        accept=".json"
        hidden
        aria-label="Agent file"
        onChange={(event) => {
          void read(event.target.files?.[0]);
          event.target.value = ""; // Permite escolher de novo o mesmo arquivo.
        }}
      />
      <Button variant="secondary" onClick={() => input.current?.click()}>
        Import from a file
      </Button>
      {isInvalid && (
        <p role="alert" className="text-detail text-danger">
          This is not a CubeTrail agent file.
        </p>
      )}
      {file && (
        <ConfirmDialog
          title={`Import ${file.name}?`}
          confirmLabel="Import agent"
          isDanger={false}
          isWorking={importAgent.isPending}
          error={importAgent.error}
          onConfirm={() => importAgent.mutate(file, { onSuccess: onImported })}
          onClose={() => setFile(undefined)}
        >
          <p>The agent will follow this text. Import it only if you trust who wrote it. It starts by asking before it changes files or runs commands.</p>
          <FileText title="Instructions" text={file.instructions || "None"} />
          {file.skills.map((skill) => {
            const isKept = skills.some(({ name }) => name === skill.name);
            return <FileText key={skill.name} title={`Skill: ${skill.name}`} text={isKept ? "You already have a skill with this name. Yours stays as it is." : `${skill.description}\n\n${skill.steps}`} />;
          })}
        </ConfirmDialog>
      )}
    </>
  );
}

export function FileText({ title, text }: { title: string; text: string }) {
  return (
    <section className="mt-4">
      <h3 className="text-detail font-semibold text-ink wrap-anywhere">{title}</h3>
      <pre tabIndex={0} aria-label={title} className="mt-1 max-h-48 overflow-y-auto rounded-field bg-canvas px-4 py-3 font-mono text-label whitespace-pre-wrap wrap-anywhere">
        {revealHiddenCharacters(text)}
      </pre>
    </section>
  );
}
