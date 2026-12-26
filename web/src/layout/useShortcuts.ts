import { useEffect, useEffectEvent } from "react";
import { useLocation, useNavigate } from "react-router";
import type { Agent } from "../domain/agent";
import { buildNewThreadPath, ROUTES } from "../routes";
import { isShortcut } from "../shared/shortcuts";

/** Atalhos de todas as telas. */
export function useShortcuts(agents: Agent[], onSearch: () => void) {
  const navigate = useNavigate();
  const { pathname } = useLocation();

  const handleKeyDown = useEffectEvent((event: KeyboardEvent) => {
    if (!isShortcut(event)) return;
    const agent = agents.find(({ id }) => pathname.startsWith(`/agents/${encodeURIComponent(id)}`)) ?? agents[0];
    const key = event.key.toLowerCase();
    if (key === "k" && !event.shiftKey) onSearch();
    else if (key === "o" && event.shiftKey && agent) void navigate(buildNewThreadPath(agent.id));
    else if (key === "," && !event.shiftKey) void navigate(ROUTES.settings);
    else return;
    event.preventDefault();
  });

  useEffect(() => {
    window.addEventListener("keydown", handleKeyDown);
    return () => window.removeEventListener("keydown", handleKeyDown);
  }, []);
}
