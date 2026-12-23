import { Navigate, Route, Routes } from "react-router";
import { useAgents } from "./api/conversations";
import { EditAgentPage, NewAgentPage } from "./features/agents/AgentPages";
import { ComingSoonPage } from "./features/comingSoon/ComingSoonPage";
import { ConversationPage } from "./features/conversation/ConversationPage";
import { PluginsPage } from "./features/plugins/PluginsPage";
import { SchedulesPage } from "./features/schedules/SchedulesPage";
import { SettingsPage } from "./features/settings/SettingsPage";
import { AppLayout } from "./layout/AppLayout";
import { buildAgentPath, ROUTES } from "./routes";

export function App() {
  return (
    <Routes>
      <Route element={<AppLayout />}>
        <Route path={ROUTES.agent} element={<ConversationPage />} />
        <Route path={ROUTES.thread} element={<ConversationPage />} />
        <Route path={ROUTES.newThread} element={<ConversationPage isNew />} />
        <Route path={ROUTES.newAgent} element={<NewAgentPage />} />
        <Route path={ROUTES.editAgent} element={<EditAgentPage />} />
        <Route path={ROUTES.schedules} element={<SchedulesPage />} />
        <Route path={ROUTES.plugins} element={<PluginsPage />} />
        <Route path={ROUTES.activity} element={<ComingSoonPage title="Atividade" />} />
        <Route path={ROUTES.settings} element={<SettingsPage />} />
        <Route path="*" element={<OpenFirstAgent />} />
      </Route>
    </Routes>
  );
}

function OpenFirstAgent() {
  const { data: agents = [] } = useAgents();
  return <Navigate to={agents[0] ? buildAgentPath(agents[0].id) : ROUTES.newAgent} replace />;
}
