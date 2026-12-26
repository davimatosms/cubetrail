import { X } from "lucide-react";
import { useState } from "react";
import { Link } from "react-router";
import { useDeletePage } from "../../api/pages";
import type { ReportPage } from "../../domain/page";
import { buildThreadPath } from "../../routes";
import { formatMoment } from "../../shared/time/formatActivityTime";
import { ConfirmDialog } from "../../shared/ui/ConfirmDialog";
import { MarkdownText } from "../conversation/MarkdownText";
import { animatePanel } from "../../shared/motion/enterAndLeave";

const ACTION = "rounded-full bg-bubble px-5 py-2.5 text-sm font-semibold hover:brightness-125";

export function ReportPanel({ page, onClose }: { page: ReportPage; onClose: () => void }) {
  const [isDeleting, setIsDeleting] = useState(false);
  const deletePage = useDeletePage();
  return (
    <aside ref={animatePanel} aria-label={`Page ${page.title}`} className="flex min-w-0 flex-1 flex-col overflow-hidden rounded-2xl bg-panel max-lg:fixed max-lg:inset-2 max-lg:z-10">
      <header className="flex flex-wrap items-center gap-3 border-b border-line p-3 pl-6">
        <div className="min-w-0 flex-1">
          <h2 className="truncate font-semibold">{page.title}</h2>
          <p className="text-[13px] text-ink-muted">Updated {formatMoment(new Date(page.updated_at), new Date())}</p>
        </div>
        {page.thread_id && (
          <Link to={buildThreadPath(page.owner_id, page.thread_id)} className={ACTION}>
            Conversation
          </Link>
        )}
        <button type="button" onClick={() => setIsDeleting(true)} className={ACTION}>
          Delete
        </button>
        <button type="button" onClick={onClose} aria-label="Close page" className="rounded-lg p-2 text-ink-muted hover:text-ink">
          <X size={18} aria-hidden="true" />
        </button>
      </header>
      <div tabIndex={0} role="region" aria-label="Content" className="min-h-0 flex-1 overflow-auto px-8 py-6">
        <MarkdownText text={page.content} />
      </div>
      {isDeleting && (
        <ConfirmDialog
          title={`Delete ${page.title}?`}
          confirmLabel="Delete"
          isWorking={deletePage.isPending}
          error={deletePage.error}
          onConfirm={() => deletePage.mutate(page.id, { onSuccess: onClose })}
          onClose={() => setIsDeleting(false)}
        >
          The page is removed for good. The conversations stay.
        </ConfirmDialog>
      )}
    </aside>
  );
}
