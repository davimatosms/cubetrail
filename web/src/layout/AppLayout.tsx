import { Navigate, Outlet } from "react-router";
import { hasErrorCode } from "../api/client";
import { useAgents } from "../api/conversations";
import { useLive } from "../api/liveContext";
import { useOnboarding } from "../api/onboarding";
import { ROUTES } from "../routes";
import { Button } from "../shared/ui/Button";
import { EmptyState } from "../shared/feedback/Notice";
import { Sidebar } from "./Sidebar";

export function AppLayout() {
  const agents = useAgents();
  const onboarding = useOnboarding();
  const { isConnected, commandError, dismissCommandError } = useLive();

  if (hasErrorCode(agents.error, "unauthenticated")) {
    return (
      <div className="flex h-full p-2">
        <EmptyState title="Esta sessão terminou">O CubeTrail foi reiniciado. Abra o endereço novo que ele mostrou ao iniciar.</EmptyState>
      </div>
    );
  }
  if (agents.isPending || onboarding.isPending) return <p role="status" className="sr-only">Carregando</p>;
  if (!agents.data) {
    return (
      <div className="flex h-full p-2">
        <EmptyState title="Não foi possível abrir">
          <p>{agents.error?.message}</p>
          <Button className="mt-5" onClick={() => void agents.refetch()}>
            Tentar de novo
          </Button>
        </EmptyState>
      </div>
    );
  }

  if (onboarding.data && !onboarding.data.done) return <Navigate to={ROUTES.onboarding} replace />;

  return (
    <div className="flex h-full flex-col p-2">
      {!isConnected && (
        <p role="status" className="mb-2 rounded-xl bg-card px-4 py-2 text-center text-[13px] text-ink-muted">
          Sem conexão com o CubeTrail. Tentando de novo.
        </p>
      )}
      {commandError && (
        <div role="alert" className="mb-2 flex items-center justify-center gap-4 rounded-xl bg-card px-4 py-2 text-[13px] text-danger">
          {commandError}
          <button type="button" onClick={dismissCommandError} className="text-ink-muted underline underline-offset-2 hover:text-ink">
            Fechar
          </button>
        </div>
      )}
      <div className="flex min-h-0 flex-1 gap-1">
        <Sidebar agents={agents.data} />
        <Outlet />
      </div>
    </div>
  );
}
