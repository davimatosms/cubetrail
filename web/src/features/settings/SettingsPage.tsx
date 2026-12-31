import { useVersion } from "../../api/version";
import { Page } from "../../shared/ui/Page";
import { AccountsSection } from "../aiProviders/AccountsSection";
import { AppearanceSection } from "./AppearanceSection";
import { DefaultModelsSection } from "./DefaultModelsSection";
import { KeysSection } from "../aiProviders/KeysSection";
import { LimitsSection } from "./LimitsSection";
import { NotificationsSection } from "./NotificationsSection";
import { OllamaSection } from "../aiProviders/OllamaSection";
import { PermissionRulesSection } from "./PermissionRulesSection";
import { ProjectSection } from "./ProjectSection";
import { HooksSection } from "./HooksSection";
import { ReviewerSection } from "./ReviewerSection";
import { ShortcutSection } from "./ShortcutSection";
import { SharedMemorySection } from "./SharedMemorySection";

export function SettingsPage() {
  const version = useVersion().data?.version;
  return (
    <Page title="Settings">
      <div className="grid items-start gap-x-5 gap-y-8 xl:grid-cols-2">
        <div className="flex min-w-0 flex-col gap-8">
          <AccountsSection />
          <DefaultModelsSection />
          <KeysSection />
          <OllamaSection />
        </div>
        <div className="flex min-w-0 flex-col gap-8">
          <ProjectSection />
          <SharedMemorySection />
          <PermissionRulesSection />
          <ReviewerSection />
          <HooksSection />
          <LimitsSection />
          <ShortcutSection />
          <NotificationsSection />
          <AppearanceSection />
        </div>
      </div>
      {version && <p className="mt-8 text-detail text-ink-muted">CubeTrail {version}. Once a day, it asks the CubeTrail site if there is a newer version. Nothing about you is sent.</p>}
    </Page>
  );
}
