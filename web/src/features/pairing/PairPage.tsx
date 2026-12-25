import { useQueryClient } from "@tanstack/react-query";
import { useState, type FormEvent } from "react";
import { useNavigate } from "react-router";
import { usePairPhone } from "../../api/phones";
import { ErrorNotice } from "../../shared/feedback/Notice";
import { Button } from "../../shared/ui/Button";
import { TextField } from "../../shared/ui/TextField";

/** Aberta no celular, com o código que aparece no computador. */
export function PairPage() {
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
      <h1 className="text-2xl font-semibold">Pair this phone</h1>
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
