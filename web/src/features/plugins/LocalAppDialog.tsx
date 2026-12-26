import { useState } from "react";
import { ApiError } from "../../api/client";
import { useConnectLocalApp } from "../../api/connections";
import type { Connection } from "../../domain/connection";
import { revealHiddenCharacters } from "../../domain/fileChange";
import { ErrorNotice } from "../../shared/feedback/Notice";
import { Button } from "../../shared/ui/Button";
import { Dialog } from "../../shared/ui/Dialog";
import { TextArea } from "../../shared/ui/TextArea";
import { TextField } from "../../shared/ui/TextField";

interface LocalAppDialogProps {
  onConnected: (connection: Connection) => void;
  onClose: () => void;
}

/** O comando roda com o acesso da pessoa, por isso ela o revisa antes da primeira vez. */
export function LocalAppDialog({ onConnected, onClose }: LocalAppDialogProps) {
  const [name, setName] = useState("");
  const [command, setCommand] = useState("");
  const [variables, setVariables] = useState("");
  const [trustsReadOnly, setTrustsReadOnly] = useState(false);
  const [isReviewing, setIsReviewing] = useState(false);
  const connect = useConnectLocalApp();
  const error = connect.error;
  const field = error instanceof ApiError ? error.field : undefined;
  const errorOf = (name: string) => (field === name ? error?.message : undefined);

  if (isReviewing) {
    return (
      <Dialog title={`Run ${name.trim()} on this computer?`} onClose={onClose}>
        <p className="text-ink-muted">CubeTrail runs this command now, and again whenever an agent uses the app:</p>
        <pre className="overflow-x-auto rounded-field bg-canvas px-4 py-3 font-mono text-detail whitespace-pre-wrap wrap-anywhere">{revealHiddenCharacters(command.trim())}</pre>
        <p className="text-detail text-attention">It is not isolated: it can read and change any file you can. Continue only if you trust who made it.</p>
        <div className="flex flex-wrap justify-end gap-3">
          <Button variant="secondary" disabled={connect.isPending} onClick={() => setIsReviewing(false)}>
            Back
          </Button>
          <Button
            disabled={connect.isPending}
            onClick={() =>
              connect.mutate(
                { name: name.trim(), command: command.trim(), variables, trusts_read_only: trustsReadOnly, confirmed: true },
                { onSuccess: onConnected, onError: () => setIsReviewing(false) },
              )
            }
          >
            {connect.isPending ? "Starting" : "Run and connect"}
          </Button>
        </div>
      </Dialog>
    );
  }

  return (
    <Dialog title="Connect an app on this computer" onClose={onClose}>
      <form
        className="flex flex-col gap-4"
        onSubmit={(event) => {
          event.preventDefault();
          setIsReviewing(true);
        }}
      >
        <TextField label="Name" value={name} onChange={(event) => setName(event.target.value)} error={errorOf("name")} autoFocus />
        <TextField label="Command" placeholder="npx -y package-name" spellCheck={false} value={command} onChange={(event) => setCommand(event.target.value)} hint="It starts an MCP server. Do not put passwords here." error={errorOf("command")} />
        <TextArea label="Variables" placeholder="API_KEY=value" rows={3} spellCheck={false} autoComplete="off" value={variables} onChange={(event) => setVariables(event.target.value)} hint="Optional, one per line. Kept in the system vault and never shown again." />
        <label className="flex items-start gap-3">
          <input type="checkbox" checked={trustsReadOnly} onChange={(event) => setTrustsReadOnly(event.target.checked)} className="mt-1 size-4 accent-success" />
          <span>
            Read without asking for approval
            <span className="block text-detail text-ink-muted">Only for what the app declares as read-only. Any change still asks.</span>
          </span>
        </label>
        {error && !["name", "command"].includes(field ?? "") && <ErrorNotice error={error} />}
        <Button type="submit" className="self-end" disabled={!name.trim() || !command.trim()}>
          Review
        </Button>
      </form>
    </Dialog>
  );
}
