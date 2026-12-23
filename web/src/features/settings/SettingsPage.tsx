import { Page } from "../../shared/ui/Page";
import { AccountsSection } from "./AccountsSection";
import { DefaultModelsSection } from "./DefaultModelsSection";
import { KeysSection } from "./KeysSection";
import { OllamaSection } from "./OllamaSection";

export function SettingsPage() {
  return (
    <Page title="Configurações">
      <div className="grid items-start gap-x-5 gap-y-8 xl:grid-cols-2">
        <div className="flex min-w-0 flex-col gap-8">
          <AccountsSection />
          <OllamaSection />
          <DefaultModelsSection />
          <KeysSection />
        </div>
      </div>
    </Page>
  );
}
