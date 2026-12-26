import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useState, type FormEvent } from "react";
import { useNavigate } from "react-router";
import { usePairPhone } from "../../api/phones";
import { isRelayed, pairByLink, readPairingLink } from "../../api/relay";
import { ErrorNotice } from "../../shared/feedback/Notice";
import { Button } from "../../shared/ui/Button";
import { TextField } from "../../shared/ui/TextField";

/** Aberta no celular, pela câmera ou com o código que aparece no computador. */
export function PairPage() {
  return isRelayed() ? <PairByQR /> : <PairByCode />;
}

function PairByQR() {
  // Lido uma vez: o endereço leva a chave, e a página a tira da barra e do histórico assim que pareia.
  const [identity] = useState(() => readPairingLink(window.location.hash));
  const [name, setName] = useState("My phone");
  const pair = useMutation({
    mutationFn: (phoneName: string) => (identity ? pairByLink(identity, phoneName) : Promise.resolve()),
    // Recarrega, para a conexão começar com a chave nova.
    onSuccess: () => window.location.replace("/"),
  });

  if (!identity) {
    return (
      <main className="mx-auto flex min-h-full max-w-sm flex-col justify-center p-6 text-center">
        <h1 className="text-page font-semibold">Pair this phone</h1>
        <p className="mt-2 text-ink-muted">On your computer, open Settings in CubeTrail, go to Phone and point the camera of this phone at the QR code.</p>
      </main>
    );
  }
  return (
    <main className="mx-auto flex min-h-full max-w-sm flex-col justify-center p-6">
      <img src="/icon.svg" alt="" className="mx-auto size-22" />
      <h1 className="mt-6 text-center text-page font-semibold">Pair this phone?</h1>
      <p className="mt-2 text-center text-ink-muted">It can chat and answer requests. It cannot change settings.</p>
      <form
        onSubmit={(event) => {
          event.preventDefault();
          pair.mutate(name);
        }}
        className="mt-6 flex flex-col gap-5"
      >
        <TextField label="Name of this phone" value={name} maxLength={60} onChange={(event) => setName(event.target.value)} />
        {pair.error && <ErrorNotice error={pair.error} />}
        <Button type="submit" disabled={!name.trim() || pair.isPending || pair.isSuccess}>
          Pair
        </Button>
      </form>
    </main>
  );
}

function PairByCode() {
  const client = useQueryClient();
  const navigate = useNavigate();
  const pair = usePairPhone();
  const [code, setCode] = useState("");
  const [name, setName] = useState("My phone");

  function handleSubmit(event: FormEvent) {
    event.preventDefault();
    pair.mutate(
      { code, name },
      {
        onSuccess: async () => {
          await client.resetQueries();
          void navigate("/", { replace: true });
        },
      },
    );
  }

  return (
    <main className="mx-auto flex min-h-full max-w-sm flex-col justify-center p-6">
      <h1 className="text-page font-semibold">Pair this phone</h1>
      <p className="mt-2 text-ink-muted">On your computer, open Settings in CubeTrail and choose Pair a phone.</p>
      <form onSubmit={handleSubmit} className="mt-6 flex flex-col gap-5">
        <TextField label="Code" value={code} onChange={(event) => setCode(event.target.value)} autoComplete="one-time-code" autoCapitalize="characters" spellCheck={false} />
        <TextField label="Name of this phone" value={name} maxLength={60} onChange={(event) => setName(event.target.value)} />
        {pair.error && <ErrorNotice error={pair.error} />}
        <Button type="submit" disabled={!code.trim() || !name.trim() || pair.isPending}>
          Pair
        </Button>
      </form>
    </main>
  );
}
