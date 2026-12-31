import { Navigate, Route, Routes } from "react-router";
import { useAgents } from "./api/conversations";
import { ActionLogPage } from "./features/activity/ActionLogPage";
import { ActivityPage } from "./features/activity/ActivityPage";
import { EditAgentPage, NewAgentPage } from "./features/agents/AgentPages";
import { AskPage } from "./features/ask/AskPage";
import { ConversationPage } from "./features/conversation/ConversationPage";
import { IslandPage } from "./features/island/IslandPage";
import { LibraryPage } from "./features/library/LibraryPage";
import { OnboardingPage } from "./features/onboarding/OnboardingPage";
import { PairPage } from "./features/pairing/PairPage";
import { PluginsPage } from "./features/plugins/PluginsPage";
import { SkillsPage } from "./features/plugins/SkillsPage";
import { SchedulesPage } from "./features/schedules/SchedulesPage";
import { SettingsPage } from "./features/settings/SettingsPage";
import { AppLayout } from "./layout/AppLayout";
import { buildAgentPath, ROUTES } from "./routes";

export function App() {
  return (
    <Routes>
      <Route path={ROUTES.onboarding} element={<OnboardingPage />} />
      <Route path={ROUTES.pair} element={<PairPage />} />
      <Route path={ROUTES.island} element={<IslandPage />} />
      <Route path={ROUTES.ask} element={<AskPage />} />
      <Route element={<AppLayout />}>
        <Route path={ROUTES.agent} element={<ConversationPage />} />
        <Route path={ROUTES.thread} element={<ConversationPage />} />
        <Route path={ROUTES.newThread} element={<ConversationPage isNew />} />
        <Route path={ROUTES.newAgent} element={<NewAgentPage />} />
        <Route path={ROUTES.editAgent} element={<EditAgentPage />} />
        <Route path={ROUTES.schedules} element={<SchedulesPage />} />
        <Route path={ROUTES.library} element={<LibraryPage />} />
        <Route path={ROUTES.plugins} element={<PluginsPage />} />
        <Route path={ROUTES.skills} element={<SkillsPage />} />
        <Route path={ROUTES.actionLog} element={<ActionLogPage />} />
        <Route path={ROUTES.activity} element={<ActivityPage />} />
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
