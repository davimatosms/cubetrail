import { Outlet } from "react-router";
import { Sidebar } from "./Sidebar";

export function AppLayout() {
  return (
    <div className="flex h-full gap-1 p-2">
      <Sidebar />
      <Outlet />
    </div>
  );
}
