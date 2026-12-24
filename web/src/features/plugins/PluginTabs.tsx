import { NavLink } from "react-router";
import { ROUTES } from "../../routes";

const TABS = [
  { label: "Apps", path: ROUTES.plugins },
  { label: "Skills", path: ROUTES.skills },
];

export function PluginTabs() {
  return (
    <nav aria-label="Kinds of plugin" className="mb-6 flex gap-5 border-b border-line">
      {TABS.map(({ label, path }) => (
        <NavLink key={path} to={path} end className={({ isActive }) => `-mb-px border-b-2 pb-2.5 font-medium ${isActive ? "border-ink text-ink" : "border-transparent text-ink-muted hover:text-ink"}`}>
          {label}
        </NavLink>
      ))}
    </nav>
  );
}
