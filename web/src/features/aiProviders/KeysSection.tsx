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
    <details className="group rounded-[20px] border border-line bg-card px-5">
      <summary className="cursor-pointer list-none rounded-[20px]">
        <CardRow Icon={KeyRound} title="Chaves de API" description="Opcional, com cobrança por uso feita por cada empresa">
          <span aria-hidden="true" className="text-lg text-ink-muted transition-transform group-open:rotate-90">
            ›
          </span>
        </CardRow>
      </summary>
      <div className="divide-y divide-line border-t border-line">
        {providers.map((provider) => (
          <CardRow key={provider.id} title={provider.name} description={provider.connected ? `Chave terminada em ${provider.key_hint ?? "…"}` : "Sem chave"} isConnected={provider.connected}>
            <Button variant="secondary" aria-label={`${provider.connected ? "Trocar" : "Adicionar"} chave de ${provider.name}`} onClick={() => setEditing(provider)}>
              {provider.connected ? "Trocar" : "Adicionar"}
            </Button>
            {provider.connected && (
              <Button variant="secondary" aria-label={`Remover chave de ${provider.name}`} disabled={forget.isPending} onClick={() => forget.mutate(provider.id)}>
                Remover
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
    <Dialog title={`Chave de ${provider.name}`} onClose={onClose}>
      <form
        className="flex flex-col gap-4"
        onSubmit={(event) => {
          event.preventDefault();
          save.mutate(key.trim(), { onSuccess: onClose });
        }}
      >
        <TextField
          label="Chave de API"
          type="password"
          autoComplete="off"
          value={key}
          onChange={(event) => setKey(event.target.value)}
          hint="Fica guardada no cofre do sistema. Não aparece de novo na tela."
          error={save.error?.message}
          autoFocus
        />
        <Button type="submit" className="self-end" disabled={key.trim() === "" || save.isPending}>
          {save.isPending ? "Conferindo" : "Salvar"}
        </Button>
      </form>
    </Dialog>
  );
}
