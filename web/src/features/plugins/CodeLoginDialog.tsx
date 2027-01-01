import { ExternalLink } from "lucide-react";
import { useState } from "react";
import { Button, BUTTON_LINK } from "../../shared/ui/Button";
import { Dialog } from "../../shared/ui/Dialog";

interface CodeLoginDialogProps {
  name: string;
  code: { text: string; url: string };
  onCancel: () => void;
}

export function CodeLoginDialog({ name, code, onCancel }: CodeLoginDialogProps) {
  const [isOpen, setIsOpen] = useState(false);
  return (
    <Dialog title={`Connect ${name}`} onClose={onCancel}>
      <p className="text-ink-muted">{isOpen ? `Paste this code on ${name} and approve. This window closes by itself.` : `${name} will ask for this code. We copy it for you.`}</p>
      <p aria-label={`Code ${code.text.split("").join(" ")}`} className="my-6 rounded-card bg-canvas py-6 text-center font-mono text-[2.5rem] leading-none font-semibold tracking-[0.12em] select-all">
        {code.text}
      </p>
      {isOpen && (
        <p role="status" className="mb-6 flex items-center justify-center gap-2.5 text-ink-muted">
          <span aria-hidden="true" className="size-2 animate-pulse rounded-full bg-news motion-reduce:animate-none" />
          Waiting for {name}
        </p>
      )}
      <div className="flex flex-wrap justify-end gap-3">
        <Button variant="secondary" onClick={onCancel}>
          Cancel
        </Button>
        <a
          href={code.url}
          target="_blank"
          rel="noreferrer"
          onClick={() => {
            void navigator.clipboard.writeText(code.text).catch(() => undefined);
            setIsOpen(true);
          }}
          className={isOpen ? BUTTON_LINK : "inline-flex h-10 items-center gap-2 rounded-full bg-ink px-5 font-semibold text-ink-inverse"}
        >
          {isOpen ? `Open ${name} again` : `Copy code and open ${name}`}
          {!isOpen && <ExternalLink size={16} aria-hidden="true" />}
        </a>
      </div>
    </Dialog>
  );
}
