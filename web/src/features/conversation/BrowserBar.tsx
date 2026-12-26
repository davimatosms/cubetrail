import { Globe } from "lucide-react";
import { useBrowserAddress, useCloseBrowser, useShowBrowser } from "../../api/browser";
import { ErrorNotice } from "../../shared/feedback/Notice";

/** O navegador é uma janela à parte, que a pessoa pode ver e usar quando quiser. */
export function BrowserBar({ threadId }: { threadId: string }) {
  const { data: url } = useBrowserAddress(threadId);
  const show = useShowBrowser(threadId);
  const close = useCloseBrowser(threadId);
  if (!url) return null;
  const site = (URL.canParse(url) && new URL(url).hostname) || "a new page";
  const error = show.error ?? close.error;

  return (
    <section aria-label="Browser" className="mx-4 mt-2 rounded-card border border-line px-4 py-2 text-detail">
      <div className="flex items-center gap-3">
        <Globe size={14} aria-hidden="true" className="shrink-0 text-success" />
        <p className="min-w-0 flex-1 truncate" title={url}>
          Browser open on {site}
        </p>
        <button type="button" disabled={show.isPending} onClick={() => show.mutate()} className="text-ink-muted hover:text-ink">
          Show
        </button>
        <button type="button" disabled={close.isPending} onClick={() => close.mutate()} className="text-ink-muted hover:text-ink">
          Close
        </button>
      </div>
      {error && <ErrorNotice error={error} />}
    </section>
  );
}
