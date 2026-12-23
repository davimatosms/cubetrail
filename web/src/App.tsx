import { Navigate, Route, Routes } from "react-router";
import { ComingSoonPage } from "./features/comingSoon/ComingSoonPage";
import { ConversationPage } from "./features/conversation/ConversationPage";
import { AppLayout } from "./layout/AppLayout";
import { buildConversationPath, ROUTES } from "./routes";
import { useWorkspace } from "./state/workspaceContext";

export function App() {
  const { workspace } = useWorkspace();
  const firstAgent = workspace.agents[0];
  const homePath = firstAgent ? buildConversationPath(firstAgent.id) : ROUTES.newAgent;

  return (
    <Routes>
      <Route element={<AppLayout />}>
        <Route path={ROUTES.conversation} element={<ConversationPage />} />
        <Route path={ROUTES.newAgent} element={<ComingSoonPage title="Novo agente" />} />
        <Route path={ROUTES.schedules} element={<ComingSoonPage title="Agendadas" />} />
        <Route path={ROUTES.plugins} element={<ComingSoonPage title="Plugins" />} />
        <Route path={ROUTES.activity} element={<ComingSoonPage title="Atividade" />} />
        <Route path={ROUTES.settings} element={<ComingSoonPage title="Configurações" />} />
        <Route path="*" element={<Navigate to={homePath} replace />} />
      </Route>
    </Routes>
  );
}
