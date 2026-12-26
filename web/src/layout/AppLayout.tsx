import { useEffect, useState } from "react";
import { Navigate, Outlet } from "react-router";
import { hasErrorCode } from "../api/client";
import { useAgents } from "../api/conversations";
import { useLive } from "../api/liveContext";
import { useOnboarding } from "../api/onboarding";
import { useSettings } from "../api/settings";
import { ROUTES } from "../routes";
import { Button } from "../shared/ui/Button";
import { EmptyState } from "../shared/feedback/Notice";
import { SearchDialog } from "./SearchDialog";
import { Sidebar } from "./Sidebar";
import { useOpenFromMac } from "./useOpenFromMac";
import { useShortcuts } from "./useShortcuts";

export function AppLayout() {
  const agents = useAgents();
  const onboarding = useOnboarding();
  const { isConnected, commandError, dismissCommandError } = useLive();
  const [isSearching, setIsSearching] = useState(false);
  const hasAnimations = useSettings().data?.animations ?? true;
  useEffect(() => {
    document.documentElement.dataset.animations = hasAnimations ? "on" : "off";
  }, [hasAnimations]);
  useOpenFromMac();
  useShortcuts(agents.data ?? [], () => setIsSearching(true));

  if (hasErrorCode(agents.error, "unauthenticated")) {
    return (
      <div className="flex h-full p-2">
        <EmptyState title="This session has ended">CubeTrail was restarted. Open the new address it showed when starting.</EmptyState>
      </div>
    );
  }
  if (!agents.data && hasErrorCode(agents.error, "computer_offline")) {
    return (
      <div className="flex h-full p-2">
        <EmptyState title="Computer is offline">
          <p>Turn it on and open CubeTrail.</p>
          <p>This page connects by itself.</p>
        </EmptyState>
      </div>
    );
  }
  if (hasErrorCode(agents.error, "unpaired")) return <Navigate to={ROUTES.pair} replace />;
  if (agents.isPending || onboarding.isPending) return <p role="status" className="sr-only">Loading</p>;
  if (!agents.data) {
    return (
      <div className="flex h-full p-2">
        <EmptyState title="Could not open">
          <p>{agents.error?.message}</p>
          <Button className="mt-5" onClick={() => void agents.refetch()}>
            Try again
          </Button>
        </EmptyState>
      </div>
    );
  }

  if (onboarding.data && !onboarding.data.done) return <Navigate to={ROUTES.onboarding} replace />;

  return (
    <div className="flex h-full flex-col p-2">
      {!isConnected && (
        <p role="status" className="mb-2 rounded-field bg-card px-4 py-2 text-center text-detail text-ink-muted">
          No connection to CubeTrail. Trying again.
        </p>
      )}
      {commandError && (
        <div role="alert" className="mb-2 flex items-center justify-center gap-4 rounded-field bg-card px-4 py-2 text-detail text-danger">
          {commandError}
          <button type="button" onClick={dismissCommandError} className="text-ink-muted underline underline-offset-2 hover:text-ink">
            Close
          </button>
        </div>
      )}
      <div className="flex min-h-0 flex-1 gap-1">
        <Sidebar agents={agents.data} onSearch={() => setIsSearching(true)} />
        <Outlet />
      </div>
      {isSearching && <SearchDialog agents={agents.data} onClose={() => setIsSearching(false)} />}
    </div>
  );
}
