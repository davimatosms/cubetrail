import { useOnboarding } from "../../api/onboarding";
import { ErrorNotice } from "../../shared/feedback/Notice";
import { CardSection } from "../../shared/ui/Card";
import { ProjectPicker } from "../project/ProjectPicker";

export function ProjectSection() {
  const { data, error } = useOnboarding();
  if (error) return <ErrorNotice error={error} />;
  return <CardSection title="Project">{data && <ProjectPicker project={data.project} />}</CardSection>;
}
