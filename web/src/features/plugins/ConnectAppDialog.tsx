import { useState } from "react";
import { ApiError } from "../../api/client";
import { useConnectApp, useStartAppLogin } from "../../api/connections";
import type { AppAccess, CatalogApp, Connection } from "../../domain/connection";
import { ErrorNotice } from "../../shared/feedback/Notice";
import { Button } from "../../shared/ui/Button";
import { Dialog } from "../../shared/ui/Dialog";
import { Select } from "../../shared/ui/Select";
import { TextField } from "../../shared/ui/TextField";

const ACCESS_LABELS: Record<AppAccess, string> = {
  login: "Sign in with the browser",
  code: "Sign in with a code",
  token: "Access token",
  own_client: "OAuth client I created",
  none: "No sign-in",
};

const OTHER_APP_ACCESS: AppAccess[] = ["login", "token", "own_client", "none"];

interface ConnectAppDialogProps {
  /** Sem app conhecido, a pessoa informa o nome e o endereço MCP. */
  app?: CatalogApp;
  onConnected: (connection: Connection) => void;
  onClose: () => void;
}

export function ConnectAppDialog({ app, onConnected, onClose }: ConnectAppDialogProps) {
  const accessOptions = app?.access ?? OTHER_APP_ACCESS;
  const [access, setAccess] = useState<AppAccess>(accessOptions[0] ?? "login");
  const [name, setName] = useState(app?.name ?? "");
  const [url, setUrl] = useState(app?.url ?? "");
  const [token, setToken] = useState("");
  const [clientId, setClientId] = useState("");
  const [clientSecret, setClientSecret] = useState("");
  const [trustsReadOnly, setTrustsReadOnly] = useState(false);
  const connect = useConnectApp();
  const login = useStartAppLogin();

  const usesBrowser = access === "login" || access === "own_client";
  const error = usesBrowser ? login.error : connect.error;
  const field = error instanceof ApiError ? error.field : undefined;
  const errorOf = (name: string) => (field === name ? error?.message : undefined);
  const isShownInField = (!app && (field === "name" || field === "url")) || (access === "token" && field === "token");
  const isMissingField = !name.trim() || !url.trim() || (access === "token" && !token.trim()) || (access === "own_client" && !clientId.trim());

  function submit() {
    const target = { name: name.trim(), url: url.trim(), trusts_read_only: trustsReadOnly };
    if (usesBrowser) {
      const client = access === "own_client" ? { client_id: clientId.trim(), client_secret: clientSecret.trim() } : { client_id: "", client_secret: "" };
      login.mutate({ ...target, ...client }, { onSuccess: onClose });
      return;
    }
    connect.mutate({ ...target, token: access === "token" ? token.trim() : "" }, { onSuccess: onConnected });
  }

  return (
    <Dialog title={app ? `Connect ${app.name}` : "Connect another app"} onClose={onClose}>
      <form
        className="flex flex-col gap-4"
        onSubmit={(event) => {
          event.preventDefault();
          submit();
        }}
      >
        {app ? (
          <p className="text-ink-muted">
            {app.note && `${app.note} `}
            <a href={app.docs} target="_blank" rel="noreferrer" className="underline underline-offset-2 hover:text-ink">
              How to connect
            </a>
          </p>
        ) : (
          <>
            <TextField label="Name" value={name} onChange={(event) => setName(event.target.value)} error={errorOf("name")} autoFocus />
            <TextField label="MCP address" type="url" placeholder="https://" value={url} onChange={(event) => setUrl(event.target.value)} error={errorOf("url")} />
          </>
        )}
        {app?.steps && (
          <ol className="flex flex-col gap-3">
            {app.steps.map((step, index) => (
              <li key={step.text} className="flex gap-3">
                <span aria-hidden="true" className="grid size-6 shrink-0 place-items-center rounded-full bg-control text-detail font-semibold">
                  {index + 1}
                </span>
                <span className="min-w-0">
                  {step.text}{" "}
                  {step.url && (
                    <a href={step.url} target="_blank" rel="noreferrer" aria-label={`Open the page of step ${index + 1}`} className="underline underline-offset-2">
                      Open
                    </a>
                  )}
                </span>
              </li>
            ))}
          </ol>
        )}
        {accessOptions.length > 1 && (
          <label className="flex flex-col gap-2 font-medium">
            How to connect
            <Select value={access} onChange={(event) => setAccess(event.target.value as AppAccess)} className="w-full font-normal">
              {accessOptions.map((option) => (
                <option key={option} value={option}>
                  {ACCESS_LABELS[option]}
                </option>
              ))}
            </Select>
          </label>
        )}
        {access === "token" && (
          <TextField label="Token" type="password" autoComplete="off" value={token} onChange={(event) => setToken(event.target.value)} hint="Kept in the system vault. It is never shown again." error={errorOf("token")} />
        )}
        {access === "own_client" && (
          <>
            <TextField label="Client ID" autoComplete="off" value={clientId} onChange={(event) => setClientId(event.target.value)} />
            <TextField label="Client secret" type="password" autoComplete="off" value={clientSecret} onChange={(event) => setClientSecret(event.target.value)} hint="Leave it empty if the app does not use one." />
          </>
        )}
        <label className="flex items-start gap-3">
          <input type="checkbox" checked={trustsReadOnly} onChange={(event) => setTrustsReadOnly(event.target.checked)} className="mt-1 size-4 accent-success" />
          <span>
            Read without asking for approval
            <span className="block text-detail text-ink-muted">Only for what the app declares as read-only. Any change still asks.</span>
          </span>
        </label>
        {error && !isShownInField && <ErrorNotice error={error} />}
        <Button type="submit" className="self-end" disabled={isMissingField || connect.isPending || login.isPending}>
          {usesBrowser ? "Continue in the browser" : connect.isPending ? "Connecting" : "Connect"}
        </Button>
      </form>
    </Dialog>
  );
}
