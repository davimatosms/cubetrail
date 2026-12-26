import { X } from "lucide-react";
import { useAttachmentText } from "../../api/attachments";
import { useAttachmentUrl } from "../../api/useAttachmentUrl";
import { describeAttachment, getFileKind, type Attachment } from "../../domain/attachment";
import { ErrorNotice } from "../../shared/feedback/Notice";
import { MarkdownText } from "../conversation/MarkdownText";
import { animatePanel } from "../../shared/motion/enterAndLeave";

export function FilePreviewPanel({ file, onClose }: { file: Attachment; onClose: () => void }) {
  const url = useAttachmentUrl(file.id);
  return (
    <aside ref={animatePanel} aria-label={`Preview of ${file.name}`} className="flex min-w-0 flex-1 flex-col overflow-hidden rounded-2xl bg-panel max-lg:fixed max-lg:inset-2 max-lg:z-10">
      <header className="flex items-center gap-3 border-b border-line p-3 pl-6">
        <p className="min-w-0 flex-1">
          <span className="block truncate font-semibold">{file.name}</span>
          <span className="block text-[13px] text-ink-muted">{describeAttachment(file)}</span>
        </p>
        <a href={url} download={file.name} className="rounded-full bg-bubble px-5 py-2.5 text-sm font-semibold hover:brightness-125">
          Download
        </a>
        <button type="button" onClick={onClose} aria-label="Close preview" className="rounded-lg p-2 text-ink-muted hover:text-ink">
          <X size={18} aria-hidden="true" />
        </button>
      </header>
      <FileContent file={file} />
    </aside>
  );
}

function FileContent({ file }: { file: Attachment }) {
  const kind = getFileKind(file);
  const url = useAttachmentUrl(file.id);
  const isText = kind !== "image" && kind !== "pdf";
  const { data: text, error } = useAttachmentText(file.id, isText);

  if (kind === "image") {
    return (
      <div className="grid min-h-0 flex-1 place-items-center overflow-auto p-6">
        <img src={url} alt={file.name} className="max-w-full" />
      </div>
    );
  }
  if (kind === "pdf") return <iframe src={url} title={file.name} className="min-h-0 flex-1 bg-white" />;
  if (error) {
    return (
      <div className="p-6">
        <ErrorNotice error={error} />
      </div>
    );
  }
  if (text === undefined) return <div className="flex-1" aria-busy="true" />;
  if (kind === "html") {
    return (
      <>
        {/* sandbox vazio: sem scripts, formulários nem acesso ao CubeTrail. A política da página, que o srcdoc herda, corta a rede. */}
        <iframe srcDoc={text} sandbox="" title={file.name} className="min-h-0 flex-1 bg-white" />
        <p className="border-t border-line px-6 py-3 text-[13px] text-ink-muted">Shown isolated: no scripts and no internet.</p>
      </>
    );
  }
  return (
    <div tabIndex={0} role="region" aria-label="Content" className="min-h-0 flex-1 overflow-auto px-8 py-6">
      {kind === "markdown" ? <MarkdownText text={text} /> : <pre className="font-mono text-[13px] whitespace-pre-wrap wrap-anywhere">{text}</pre>}
    </div>
  );
}
