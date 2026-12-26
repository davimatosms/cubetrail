import { KeyRound } from "lucide-react";
import { useState } from "react";
import { useKeyProviders, useProviderAction, type KeyProvider } from "../../api/aiProviders";
import { request } from "../../api/client";
import { ErrorNotice } from "../../shared/feedback/Notice";
import { Button } from "../../shared/ui/Button";
import { CardRow } from "../../shared/ui/Card";
import { Dialog } from "../../shared/ui/Dialog";
import { TextField } from "../../shared/ui/TextField";

/** Opção secundária: quem tem plano ou Ollama não precisa dela. */
export function KeysSection() {
  const { data: providers = [], error } = useKeyProviders();
  const [editing, setEditing] = useState<KeyProvider | null>(null);
  const forget = useProviderAction((id: string) => request("DELETE", `/providers/${id}/key`));
  const failure = error ?? forget.error;

  return (
    <details className="group rounded-panel border border-line bg-card px-5">
      <summary className="cursor-pointer list-none rounded-panel">
        <CardRow Icon={KeyRound} title="API keys" description="Optional, billed by usage by each company">
          <span aria-hidden="true" className="text-section text-ink-muted transition-transform group-open:rotate-90">
            ›
          </span>
        </CardRow>
      </summary>
      <div className="divide-y divide-line border-t border-line">
        {providers.map((provider) => (
          <CardRow key={provider.id} title={provider.name} description={provider.connected ? `Key ending in ${provider.key_hint ?? "…"}` : "No key"} isConnected={provider.connected}>
            <Button variant="secondary" aria-label={`${provider.connected ? "Replace" : "Add"} ${provider.name} key`} onClick={() => setEditing(provider)}>
              {provider.connected ? "Replace" : "Add"}
            </Button>
            {provider.connected && (
              <Button variant="secondary" aria-label={`Remove ${provider.name} key`} disabled={forget.isPending} onClick={() => forget.mutate(provider.id)}>
                Remove
              </Button>
            )}
          </CardRow>
        ))}
        {failure && (
          <div className="py-3">
            <ErrorNotice error={failure} />
          </div>
        )}
      </div>
      {editing && <KeyDialog provider={editing} onClose={() => setEditing(null)} />}
    </details>
  );
}

function KeyDialog({ provider, onClose }: { provider: KeyProvider; onClose: () => void }) {
  const [key, setKey] = useState("");
  const save = useProviderAction((value: string) => request("PUT", `/providers/${provider.id}/key`, { key: value }));

  return (
    <Dialog title={`${provider.name} key`} onClose={onClose}>
      <form
        className="flex flex-col gap-4"
        onSubmit={(event) => {
          event.preventDefault();
          save.mutate(key.trim(), { onSuccess: onClose });
        }}
      >
        <TextField
          label="API key"
          type="password"
          autoComplete="off"
          value={key}
          onChange={(event) => setKey(event.target.value)}
          hint="Kept in the system vault. It is never shown again."
          error={save.error?.message}
          autoFocus
        />
        <Button type="submit" className="self-end" disabled={key.trim() === "" || save.isPending}>
          {save.isPending ? "Checking" : "Save"}
        </Button>
      </form>
    </Dialog>
  );
}
