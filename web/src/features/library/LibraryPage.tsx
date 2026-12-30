import { FileText } from "lucide-react";
import { useState } from "react";
import { Link, useNavigate } from "react-router";
import { buildAttachmentUrl, useCreatedFiles } from "../../api/attachments";
import { usePages } from "../../api/pages";
import { useAgents } from "../../api/conversations";
import type { Agent } from "../../domain/agent";
import { describeAttachment, isImage, type CreatedFile } from "../../domain/attachment";
import { buildNewThreadPath, buildThreadPath } from "../../routes";
import { EmptyScene } from "../../shared/feedback/EmptyScene";
import { ErrorNotice } from "../../shared/feedback/Notice";
import { AgentAvatar } from "../../shared/penguin3d/AgentAvatar";
import { formatMoment } from "../../shared/time/formatActivityTime";
import { Button } from "../../shared/ui/Button";
import { Page } from "../../shared/ui/Page";
import { Select } from "../../shared/ui/Select";
import { FilePreviewPanel } from "./FilePreviewPanel";
import { PagesSection } from "./PagesSection";
import { ReportPanel } from "./ReportPanel";

export function LibraryPage() {
  const navigate = useNavigate();
  const { data: agents = [] } = useAgents();
  const [agentId, setAgentId] = useState("");
  const [opened, setOpened] = useState<CreatedFile | null>(null);
  const { data, error, hasNextPage, isFetchingNextPage, fetchNextPage } = useCreatedFiles(agentId);
  const files = data?.pages.flatMap((page) => page.files) ?? [];
  const { data: allReports = [], error: reportsError } = usePages();
  const [reportId, setReportId] = useState<string>();
  const reports = allReports.filter((report) => !agentId || report.agent_id === agentId);
  const filteredAgent = agents.find(({ id }) => id === agentId);
  const author = filteredAgent ?? agents.find(({ hidden }) => !hidden);
  const report = allReports.find(({ id }) => id === reportId);

  return (
    <>
      <Page
        title="Library"
        description="What your agents made, newest first."
        action={
          <Select aria-label="Filter by agent" value={agentId} onChange={(event) => setAgentId(event.target.value)} className="w-44">
            <option value="">All agents</option>
            {agents.map(({ id, name }) => (
              <option key={id} value={id}>
                {name}
              </option>
            ))}
          </Select>
        }
      >
        {(error ?? reportsError) && <ErrorNotice error={error ?? reportsError} />}
        {reports.length > 0 && (
          <PagesSection
            pages={reports}
            agents={agents}
            openedId={report?.id}
            onOpen={(id) => {
              setOpened(null);
              setReportId(id);
            }}
          />
        )}
        {reports.length > 0 && files.length > 0 && <h2 className="mb-3 font-semibold">Files</h2>}
        {data && files.length === 0 && reports.length === 0 && (
          <EmptyScene
            penguin={{ look: { color: "violet", accessory: "beret" }, state: "thinking" }}
            title={filteredAgent ? `Nothing from ${filteredAgent.name} yet` : "Your shelf is empty"}
            action={author && <Button onClick={() => void navigate(buildNewThreadPath(author.id), { state: { draft: "Write a report about " } })}>Ask for a report</Button>}
          >
            Reports and files that your agents make are kept here.
          </EmptyScene>
        )}
        <ul className="grid grid-cols-[repeat(auto-fill,minmax(19rem,1fr))] gap-4">
          {files.map((file) => (
            <LibraryCard key={file.id} file={file} agent={agents.find(({ id }) => id === file.agent_id)} isOpen={file.id === opened?.id} onOpen={() => { setReportId(undefined); setOpened(file); }} />
          ))}
        </ul>
        {hasNextPage && (
          <Button variant="secondary" className="mx-auto mt-6 block" disabled={isFetchingNextPage} onClick={() => void fetchNextPage()}>
            Show older
          </Button>
        )}
      </Page>
      {opened && <FilePreviewPanel key={opened.id} file={opened} onClose={() => setOpened(null)} />}
      {report && <ReportPanel key={report.id} page={report} onClose={() => setReportId(undefined)} />}
    </>
  );
}

interface LibraryCardProps {
  file: CreatedFile;
  agent: Agent | undefined;
  isOpen: boolean;
  onOpen: () => void;
}

function LibraryCard({ file, agent, isOpen, onOpen }: LibraryCardProps) {
  return (
    <li className={`rounded-card border bg-card p-4 ${isOpen ? "border-ink-muted" : "border-line"}`}>
      <button type="button" onClick={onOpen} aria-label={`Open ${file.name}`} className="flex w-full items-center gap-4 rounded-field text-left hover:brightness-125">
        <span className="grid size-16 shrink-0 place-items-center overflow-hidden rounded-field bg-bubble">
          {isImage(file.media_type) ? <img src={buildAttachmentUrl(file.id)} alt="" loading="lazy" className="size-full object-cover" /> : <FileText size={22} aria-hidden="true" />}
        </span>
        <span className="min-w-0">
          <span className="block truncate font-medium">{file.name}</span>
          <span className="block text-detail text-ink-muted">{describeAttachment(file)}</span>
        </span>
      </button>
      <p className="mt-3 flex items-center gap-2 text-detail text-ink-muted">
        {agent && <AgentAvatar agent={agent} size={22} />}
        <span className="min-w-0 flex-1 truncate">{[agent?.name, formatMoment(new Date(file.created_at), new Date())].filter(Boolean).join(", ")}</span>
        <Link to={buildThreadPath(file.owner_id, file.thread_id)} className="shrink-0 underline underline-offset-2 hover:text-ink">
          Conversation
        </Link>
      </p>
    </li>
  );
}
