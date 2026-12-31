import { useEffect, useMemo, useRef, useState } from "react";
import { flushSync } from "react-dom";
import { useLocation, useNavigate } from "react-router";
import { useDismissTodos, useDraft, useLastModel, useMessages, useThreadApprovals, useThreads } from "../../api/conversations";
import { useFileChanges } from "../../api/fileChanges";
import { useLive } from "../../api/liveContext";
import { usePlanMode } from "../../api/planMode";
import { useAgentState } from "../../api/useAgentState";
import { useSendMessage } from "../../api/useSendMessage";
import type { Agent } from "../../domain/agent";
import type { Thread } from "../../domain/conversation";
import { addFiles, type Attachment } from "../../domain/attachment";
import { describeApproval } from "../../domain/approval";
import type { FileChange } from "../../domain/fileChange";
import type { Project } from "../../domain/project";
import { buildTimeline, foldSteps } from "../../domain/timeline";
import { ErrorNotice } from "../../shared/feedback/Notice";
import { FileChangePanel } from "../approvals/FileChangePanel";
import { FilePreviewPanel } from "../library/FilePreviewPanel";
import { BackgroundCommands } from "./BackgroundCommands";
import { BrowserBar } from "./BrowserBar";
import { ConversationHeader } from "./ConversationHeader";
import { FileDropZone } from "./FileDropZone";
import { MessageComposer } from "./MessageComposer";
import { MessageQueue } from "./MessageQueue";
import { MissingFolder } from "./MissingFolder";
import { NewConversation } from "./NewConversation";
import { ThreadBar } from "./ThreadBar";
import { Timeline } from "./Timeline";
import { buildThreadPath } from "../../routes";
import { ReturnDialog, type ReturnRequest } from "./ReturnDialog";
import { Subtasks } from "./Subtasks";
import { TaskSteps } from "./TaskSteps";
import { TimelineEntry } from "./TimelineEntry";
import { UndoDialog } from "./UndoDialog";
import { useMarkAsSeen } from "./useMarkAsSeen";

/** Largura em que a mudança cabe ao lado da conversa sem cobri-la. */
const SIDE_BY_SIDE_MIN_WIDTH = 1024;

interface ConversationViewProps {
  /** Ausente em um celular, que não troca de projeto. */
  project: Project | undefined;
  agent: Agent;
  agents: Agent[];
  thread: Thread | undefined;
  agentThreads: Thread[];
}

export function ConversationView({ project, agent, agents, thread, agentThreads }: ConversationViewProps) {
  useMarkAsSeen(agent, agentThreads[0]);
  const { sendCommand } = useLive();
  const [openFiles, setOpenFiles] = useState<FileChange[]>([]);
  const [preview, setPreview] = useState<Attachment | null>(null);
  const [chosen, setChosen] = useState<ReturnType<typeof addFiles>>({ files: [], problem: null });
  const navigate = useNavigate();
  const [returning, setReturning] = useState<ReturnRequest | null>(null);
  const [draft, setDraft] = useState({ text: useStartingDraft(), version: 0 });
  const [startsInPlanMode, setStartsInPlanMode] = useState(false);
  const planMode = usePlanMode(thread?.id);
  const dismissTodos = useDismissTodos(thread?.id);
  const lastModel = useLastModel(thread?.id, agent.id);
  const { sendMessage, error: sendError } = useSendMessage(agent.id, thread, startsInPlanMode);
  const error = sendError ?? planMode.error ?? dismissTodos.error;
  const isFolderMissing = project !== undefined && !project.valid;
  const composerRef = useRef<HTMLTextAreaElement>(null);
  /** O que a pessoa já escreveu continua no campo, antes da sugestão. */
  function suggest(prompt: string) {
    const typed = composerRef.current?.value.trim();
    setDraft(({ version }) => ({ text: typed ? `${typed}\n${prompt}` : prompt, version: version + 1 }));
  }
  const attach = (added: File[]) => setChosen(({ files }) => addFiles(files, added));

  return (
    <>
      <FileDropZone className="flex min-w-0 flex-1 flex-col rounded-panel bg-panel" onDrop={attach}>
        <ThreadBar agent={agent} thread={thread} agentThreads={agentThreads} />
        {thread ? <ThreadTimeline agent={agent} agents={agents} thread={thread} onOpenFiles={setOpenFiles} onPreview={(file) => { setOpenFiles([]); setPreview(file); }} onReturn={thread.busy ? undefined : setReturning} onUndone={() => composerRef.current?.focus()} /> : <NewConversation agent={agent} agents={agents} onSuggest={suggest} />}
        {error !== null && (
          <div className="px-4 pt-2">
            <ErrorNotice error={error} />
          </div>
        )}
        {thread && <TaskSteps todos={thread.todos ?? []} isBusy={thread.busy} onDismiss={() => dismissTodos.mutate(undefined, { onSuccess: () => composerRef.current?.focus() })} />}
        {thread && <Subtasks threadId={thread.id} />}
        {thread && <BackgroundCommands key={`background-${thread.id}`} threadId={thread.id} />}
        {thread && <BrowserBar key={`browser-${thread.id}`} threadId={thread.id} />}
        {thread && <MessageQueue key={thread.id} thread={thread} />}
        {isFolderMissing && <MissingFolder project={project} />}
        <div inert={isFolderMissing} className={isFolderMissing ? "opacity-45" : undefined}>
          <MessageComposer
            key={draft.version}
            inputRef={composerRef}
            startsFocused={draft.text !== ""}
            initialDraft={draft.text}
            agent={agent}
            files={chosen.files}
            fileProblem={chosen.problem}
            onAttach={attach}
            onRemoveFile={(file) => setChosen(({ files }) => ({ files: files.filter((other) => other !== file), problem: null }))}
            isBusy={thread?.busy ?? false}
            lastModel={lastModel}
            isPlanMode={thread ? (thread.plan_mode ?? false) : startsInPlanMode}
            onPlanModeChange={(isOn) => (thread ? planMode.mutate(isOn) : setStartsInPlanMode(isOn))}
            onSend={async (text) => {
              const wasSent = await sendMessage(text, chosen.files);
              if (wasSent) setChosen({ files: [], problem: null });
              return wasSent;
            }}
            onStop={() => thread && sendCommand({ type: "thread.stop", thread_id: thread.id, payload: {} })}
          />
        </div>
      </FileDropZone>
      {returning && thread && (
        <ReturnDialog
          {...returning}
          thread={thread}
          onClose={() => setReturning(null)}
          onDone={(target) => {
            const { text } = returning.message;
            setReturning(null);
            if (target.id === thread.id) setDraft(({ version }) => ({ text, version: version + 1 }));
            else void navigate(buildThreadPath(agent.id, target.id), { state: { draft: text } });
          }}
        />
      )}
      {openFiles.length > 0 && <FileChangePanel key={openFiles.map(({ path }) => path).join()} files={openFiles} onClose={() => { setOpenFiles([]); composerRef.current?.focus(); }} />}
      {preview && openFiles.length === 0 && <FilePreviewPanel key={preview.id} file={preview} onClose={() => { setPreview(null); composerRef.current?.focus(); }} />}
    </>
  );
}

/** Texto que veio de outra conversa. Fica no histórico do navegador, então recarregar a página não o perde. */
function useStartingDraft(): string {
  return (useLocation().state as { draft?: string } | null)?.draft ?? "";
}

interface ThreadTimelineProps {
  agent: Agent;
  agents: Agent[];
  thread: Thread;
  onOpenFiles: (files: FileChange[]) => void;
  onPreview: (file: Attachment) => void;
  onReturn: ((request: ReturnRequest) => void) | undefined;
  /** O botão de desfazer some, e o foco precisa de outro lugar. */
  onUndone: () => void;
}

function ThreadTimeline({ agent, agents, thread, onOpenFiles, onPreview, onReturn, onUndone }: ThreadTimelineProps) {
  const messages = useMessages(thread.id);
  const { data: approvals = [], isPending: isLoadingApprovals } = useThreadApprovals(thread.id);
  const draft = useDraft(thread.id);
  const { data: threads } = useThreads();
  const items = useMemo(
    () => buildTimeline({ messages: messages.data?.pages.toReversed().flatMap((page) => page.messages) ?? [], approvals, draft, isBusy: thread.busy, threads }),
    [messages.data, approvals, draft, thread.busy, threads],
  );

  const { data: changes } = useFileChanges(thread.id);
  const [undoing, setUndoing] = useState<string | null>(null);
  const shownItems = useMemo(() => foldSteps(items, thread.busy, changes), [items, thread.busy, changes]);

  // Uma mensagem achada na busca pode estar em uma página que ainda não foi carregada.
  const location = useLocation();
  const requested = Number(new URLSearchParams(location.search).get("message"));
  const loaded = messages.data?.pages.flatMap((page) => page.messages) ?? [];
  const requestedId = loaded.find(({ position }) => position === requested)?.id;
  const isMissing = requested > 0 && loaded.length > 0 && loaded.every(({ position }) => position > requested);
  const { hasNextPage, isFetching, isFetchNextPageError, fetchNextPage } = messages;
  useEffect(() => {
    if (isMissing && hasNextPage && !isFetching && !isFetchNextPageError) void fetchNextPage();
  }, [isMissing, hasNextPage, isFetching, isFetchNextPageError, fetchNextPage]);

  const pendingApproval = approvals.find(({ status }) => status === "pending");
  // As ferramentas de uma resposta rodam em ordem, então a atual é a primeira que não terminou.
  const running = items.find((item) => item.type === "toolActivity" && item.status === "running");
  const activity = useAgentState(thread, pendingApproval !== undefined, {
    isThinking: items.at(-1)?.type === "thinking",
    toolInUse: running?.type === "toolActivity" ? running.tool : undefined,
  });

  // Abre sozinha a mudança que espera resposta. Se a pessoa fechar, não insiste.
  const shownApprovalRef = useRef<string>(undefined);
  useEffect(() => {
    if (!pendingApproval || shownApprovalRef.current === pendingApproval.id || window.innerWidth < SIDE_BY_SIDE_MIN_WIDTH) return;
    shownApprovalRef.current = pendingApproval.id;
    onOpenFiles(describeApproval(pendingApproval).files);
  }, [pendingApproval, onOpenFiles]);

  return (
    <>
      <ConversationHeader agent={agent} {...activity} />
      {messages.error && (
        <div className="px-4">
          <ErrorNotice error={messages.error} />
        </div>
      )}
      <Timeline
        label={`Conversation with ${agent.name}`}
        items={shownItems}
        isHistoryLoaded={messages.data !== undefined && !isLoadingApprovals}
        requestedId={requestedId}
        requestKey={location.key}
        renderItem={(item) => <TimelineEntry item={item} owner={agent} agents={agents} onOpenFiles={onOpenFiles} onPreview={onPreview} onReturn={onReturn} onUndo={thread.busy ? undefined : setUndoing} nextApprovalId={pendingApproval?.id} />}
        hasOlder={messages.hasNextPage}
        isLoadingOlder={messages.isFetchingNextPage}
        onLoadOlder={() => void messages.fetchNextPage()}
      />
      {undoing && <UndoDialog threadId={thread.id} messageId={undoing} onClose={() => setUndoing(null)} onDone={() => { flushSync(() => setUndoing(null)); onUndone(); }} />}
    </>
  );
}
