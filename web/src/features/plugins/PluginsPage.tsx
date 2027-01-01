import { Laptop, Plus, Search, type LucideIcon } from "lucide-react";
import { useRef, useState, type ReactNode } from "react";
import { useAppCatalog, useAppLogin, useCancelAppLogin, useConnections, useStartAppLogin } from "../../api/connections";
import { useAgents } from "../../api/conversations";
import type { AppAccess, CatalogApp, Connection } from "../../domain/connection";
import { APP_ARTWORK } from "../../shared/apps/appArtwork";
import { AppIcon } from "../../shared/apps/AppIcon";
import { EmptyScene } from "../../shared/feedback/EmptyScene";
import { ErrorNotice } from "../../shared/feedback/Notice";
import { AgentAvatar } from "../../shared/penguin3d/AgentAvatar";
import { Button } from "../../shared/ui/Button";
import { Page } from "../../shared/ui/Page";
import { CodeLoginDialog } from "./CodeLoginDialog";
import { ConnectAppDialog } from "./ConnectAppDialog";
import { LocalAppDialog } from "./LocalAppDialog";
import { ManageConnectionDialog } from "./ManageConnectionDialog";
import { PluginTabs } from "./PluginTabs";

const APP_GRID = "grid gap-4 md:grid-cols-2 xl:grid-cols-3";
/** Estes acessos não pedem nada além de entrar na conta. */
const ONE_CLICK: AppAccess[] = ["login", "code"];

export function PluginsPage() {
  const startLogin = useStartAppLogin();
  const connections = useConnections();
  const catalog = useAppCatalog();
  const login = useAppLogin();
  const cancelLogin = useCancelAppLogin();
  const [search, setSearch] = useState("");
  const [connecting, setConnecting] = useState<CatalogApp | "other" | null>(null);
  const [isAddingLocal, setIsAddingLocal] = useState(false);
  const [managingId, setManagingId] = useState<string | null>(null);
  const [wasNotRevoked, setWasNotRevoked] = useState(false);
  // O servidor guarda o resultado do último login. Só interessa o que terminou com esta tela aberta.
  const [isFollowingLogin, setIsFollowingLogin] = useState(false);
  if (login.data?.in_progress && !isFollowingLogin) setIsFollowingLogin(true);
  const loginResult = isFollowingLogin && !login.data?.in_progress ? login.data : undefined;

  const availableRef = useRef<HTMLHeadingElement>(null);
  const connected = connections.data ?? [];
  const managed = connected.find(({ id }) => id === (managingId ?? loginResult?.connection_id));
  const matches = (name: string) => name.toLocaleLowerCase("en-US").includes(search.trim().toLocaleLowerCase("en-US"));
  const visibleConnected = connected.filter(({ name }) => matches(name));
  const available = (catalog.data ?? []).filter(({ name, url }) => matches(name) && !connected.some((connection) => connection.url === url));
  const loadError = connections.error ?? catalog.error;

  const isOneClick = ({ access }: CatalogApp) => access.some((way) => ONE_CLICK.includes(way));
  const readyApps = available.filter(isOneClick);
  const setupApps = available.filter((app) => !isOneClick(app));

  function connect({ name, url }: CatalogApp) {
    startLogin.mutate({ name, url, trusts_read_only: false, client_id: "", client_secret: "" });
  }

  function closeManager() {
    setManagingId(null);
    setIsFollowingLogin(false);
  }

  return (
    <Page
      title="Plugins"
      description="Connect the apps your agents can use."
      action={
        <label className="flex h-10 w-65 items-center gap-2.5 rounded-full border border-line bg-card px-4 focus-within:border-ink">
          <Search size={18} aria-hidden="true" className="text-ink-muted" />
          <input type="search" aria-label="Search apps" placeholder="Search apps" value={search} onChange={(event) => setSearch(event.target.value)} className="min-w-0 flex-1 bg-transparent outline-none placeholder:text-ink-muted" />
        </label>
      }
    >
      <PluginTabs />
      <div className="flex flex-col gap-8">
        {loadError && <ErrorNotice error={loadError} />}
        {login.data?.in_progress && !login.data.code && (
          <div role="status" className="flex flex-wrap items-center justify-between gap-3 rounded-card border border-line bg-card px-4 py-3">
            Finish sign-in in your browser.
            <Button variant="secondary" onClick={() => cancelLogin.mutate()}>
              Cancel
            </Button>
          </div>
        )}
        {startLogin.error && <ErrorNotice error={startLogin.error} />}
        {loginResult?.error && (
          <ErrorNotice error={new Error(loginResult.error)}>
            <Button variant="secondary" onClick={() => setIsFollowingLogin(false)}>
              Close notice
            </Button>
          </ErrorNotice>
        )}
        {wasNotRevoked && (
          <div role="status" className="flex flex-wrap items-center justify-between gap-3 rounded-card border border-line bg-card px-4 py-3">
            The access was deleted from this computer, but the app did not confirm that it ended. To be sure, remove CubeTrail in the app's settings.
            <Button variant="secondary" onClick={() => setWasNotRevoked(false)}>
              Got it
            </Button>
          </div>
        )}
        {connections.data?.length === 0 && !search.trim() && !login.data?.in_progress && (
          <EmptyScene
            penguin={{ look: { color: "ice", accessory: "none" }, state: "waiting" }}
            title="No apps connected"
            action={
              <Button
                onClick={() => {
                  availableRef.current?.focus({ preventScroll: true });
                  availableRef.current?.scrollIntoView();
                }}
              >
                Connect an app
              </Button>
            }
          >
            Connect GitHub, Notion, Slack and others, and choose who can use each one.
          </EmptyScene>
        )}
        {visibleConnected.length > 0 && (
          <section aria-label="Connected">
            <h2 className="mb-4 text-title font-semibold">Connected</h2>
            <ul className="grid gap-4 xl:grid-cols-2">
              {visibleConnected.map((connection) => (
                <ConnectedApp key={connection.id} connection={connection} onManage={() => setManagingId(connection.id)} />
              ))}
            </ul>
          </section>
        )}
        {readyApps.length > 0 && (
          <section aria-label="Connect in one click">
            <h2 ref={availableRef} tabIndex={-1} className="text-title font-semibold outline-none">
              Connect in one click
            </h2>
            <p className="mt-1 mb-4 text-ink-muted">Sign in with your browser and come back. Nothing to set up.</p>
            <ul className={APP_GRID}>
              {readyApps.map((app) => (
                <AppCard key={app.name} icon={<AppIcon name={app.name} />} name={app.name} description={APP_ARTWORK[app.name]?.description}>
                  <Button aria-label={`Connect ${app.name}`} disabled={startLogin.isPending || login.data?.in_progress} onClick={() => connect(app)}>
                    Connect
                  </Button>
                </AppCard>
              ))}
            </ul>
          </section>
        )}
        <section aria-label="Needs some setup">
          <h2 className="text-title font-semibold">Needs some setup</h2>
          <p className="mt-1 mb-4 text-ink-muted">These apps ask you to prepare something first. We show you each step.</p>
          <ul className={APP_GRID}>
            {setupApps.map((app) => (
              <AppCard key={app.name} icon={<AppIcon name={app.name} />} name={app.name} description={APP_ARTWORK[app.name]?.description}>
                <Button variant="secondary" aria-label={`See the steps for ${app.name}`} onClick={() => setConnecting(app)}>
                  See steps
                </Button>
              </AppCard>
            ))}
            <AppCard icon={<PlainIcon icon={Plus} />} name="Another app" description="Use your own MCP server">
              <Button variant="secondary" aria-label="Add another app" onClick={() => setConnecting("other")}>
                Add
              </Button>
            </AppCard>
            <AppCard icon={<PlainIcon icon={Laptop} />} name="App on this computer" description="An MCP server started by a command">
              <Button variant="secondary" aria-label="Add an app on this computer" onClick={() => setIsAddingLocal(true)}>
                Add
              </Button>
            </AppCard>
          </ul>
        </section>
      </div>
      {login.data?.in_progress && login.data.code && <CodeLoginDialog name={login.data.name ?? "the app"} code={login.data.code} onCancel={() => cancelLogin.mutate()} />}
      {connecting && (
        <ConnectAppDialog
          app={connecting === "other" ? undefined : connecting}
          onConnected={({ id }) => {
            setConnecting(null);
            setManagingId(id);
          }}
          onClose={() => setConnecting(null)}
        />
      )}
      {isAddingLocal && (
        <LocalAppDialog
          onConnected={({ id }) => {
            setIsAddingLocal(false);
            setManagingId(id);
          }}
          onClose={() => setIsAddingLocal(false)}
        />
      )}
      {managed && !connecting && !isAddingLocal && (
        <ManageConnectionDialog
          key={managed.id}
          connection={managed}
          onDisconnected={(revoked) => {
            setWasNotRevoked(!revoked);
            closeManager();
          }}
          onClose={closeManager}
        />
      )}
    </Page>
  );
}

function AppCard({ icon, name, description, children }: { icon: ReactNode; name: string; description?: string; children: ReactNode }) {
  return (
    <li className="flex items-center gap-3.5 rounded-card border border-line bg-card p-4">
      {icon}
      <div className="min-w-0 flex-1">
        <h3 className="font-medium">{name}</h3>
        <p className="text-detail text-ink-muted">{description}</p>
      </div>
      {children}
    </li>
  );
}

function PlainIcon({ icon: Icon }: { icon: LucideIcon }) {
  return (
    <span className="grid size-11 shrink-0 place-items-center rounded-field bg-control">
      <Icon aria-hidden="true" />
    </span>
  );
}

function ConnectedApp({ connection, onManage }: { connection: Connection; onManage: () => void }) {
  const { data: agents = [] } = useAgents();
  const users = agents.filter(({ id }) => connection.agent_ids.includes(id));
  return (
    <li className="rounded-card border border-line bg-card p-5">
      <div className="flex items-center gap-4">
        <AppIcon name={connection.name} />
        <div className="min-w-0 flex-1">
          <h3 className="truncate font-medium">{connection.name}</h3>
          <p className="text-detail text-ink-muted">
            <span aria-hidden="true" className="mr-2 inline-block size-2 rounded-full bg-success" />
            Connected, {connection.tools.length} {connection.tools.length === 1 ? "tool" : "tools"}
          </p>
        </div>
        <Button variant="secondary" aria-label={`Manage ${connection.name}`} onClick={onManage}>
          Manage
        </Button>
      </div>
      <div className="mt-4 flex min-h-7 flex-wrap items-center gap-2 text-detail text-ink-muted">
        {users.length > 0 ? "Who can use it" : "No agent can use it yet"}
        {users.map((agent) => (
          <span key={agent.id} role="img" aria-label={agent.name} title={agent.name}>
            <AgentAvatar agent={agent} size={28} />
          </span>
        ))}
      </div>
    </li>
  );
}
