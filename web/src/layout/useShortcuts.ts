import { useEffect, useEffectEvent } from "react";
import { useLocation, useNavigate } from "react-router";
import type { Agent } from "../domain/agent";
import { isPhone } from "../domain/phone";
import { buildNewThreadPath, ROUTES } from "../routes";

const isMac = /Mac|iPhone|iPad/.test(navigator.platform);

export const SHORTCUTS = {
  search: isMac ? "⌘K" : "Ctrl K",
  newThread: isMac ? "⇧⌘O" : "Ctrl Shift O",
  settings: isMac ? "⌘," : "Ctrl ,",
};

/** Atalhos de todas as telas. Ficam parados enquanto uma janela espera resposta. */
export function useShortcuts(agents: Agent[], onSearch: () => void) {
  const navigate = useNavigate();
  const { pathname } = useLocation();

  const handleKeyDown = useEffectEvent((event: KeyboardEvent) => {
    if (!(isMac ? event.metaKey : event.ctrlKey) || event.altKey || document.querySelector("dialog[open]") || isPhone()) return;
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
