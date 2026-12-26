import { FileText, X } from "lucide-react";
import { useEffect, useState } from "react";
import { useAttachmentUrl } from "../../api/useAttachmentUrl";
import { describeAttachment, describeFile, isImage, type Attachment } from "../../domain/attachment";

/** Um arquivo que já faz parte da conversa. */
export function SentAttachment({ attachment }: { attachment: Attachment }) {
  const url = useAttachmentUrl(attachment.id);
  if (isImage(attachment.media_type)) {
    return (
      <a href={url} target="_blank" rel="noreferrer" className="block overflow-hidden rounded-field border border-line">
        <img src={url} alt={attachment.name} className="max-h-72 min-h-12 max-w-full object-contain" />
      </a>
    );
  }
  return (
    <a href={url} download={attachment.name} className="block max-w-full rounded-field hover:brightness-125">
      <FileCard name={attachment.name} note={describeFile(attachment.media_type, attachment.size)} />
    </a>
  );
}

/** Um arquivo que o agente mostrou. Abre a prévia ao lado da conversa. */
export function ShownFile({ file, onOpen }: { file: Attachment; onOpen: () => void }) {
  return (
    <button type="button" onClick={onOpen} aria-label={`Open ${file.name}`} className="block max-w-full rounded-field text-left hover:brightness-125">
      {isImage(file.media_type) ? (
        <ShownImage file={file} />
      ) : (
        <FileCard name={file.name} note={describeAttachment(file)} />
      )}
    </button>
  );
}

function ShownImage({ file }: { file: Attachment }) {
  return <img src={useAttachmentUrl(file.id)} alt={file.name} className="max-h-72 min-h-12 max-w-full rounded-field border border-line object-contain" />;
}

/** Um arquivo escolhido, antes do envio. */
export function ChosenFile({ file, onRemove }: { file: File; onRemove: () => void }) {
  return (
    <li className="relative">
      {isImage(file.type) ? <Thumbnail file={file} /> : <FileCard name={file.name} note={describeFile(file.type, file.size)} />}
      <button type="button" onClick={onRemove} aria-label={`Remove ${file.name}`} className="absolute -top-2 -right-2 grid size-6 place-items-center rounded-full border border-line bg-canvas">
        <X size={12} aria-hidden="true" />
      </button>
    </li>
  );
}

function Thumbnail({ file }: { file: File }) {
  const [source, setSource] = useState<string>();
  useEffect(() => {
    const reader = new FileReader();
    reader.onload = () => setSource(reader.result as string);
    reader.readAsDataURL(file);
    return () => reader.abort();
  }, [file]);
  return <img src={source} alt={file.name} className="h-18 w-22 rounded-field border border-line object-cover" />;
}

function FileCard({ name, note }: { name: string; note: string }) {
  return (
    <span className="flex max-w-56 items-center gap-3 rounded-field border border-line bg-card px-3 py-2.5 text-detail">
      <FileText size={20} className="shrink-0 text-ink-muted" aria-hidden="true" />
      <span className="min-w-0">
        <span className="block truncate font-medium">{name}</span>
        <span className="block text-label text-ink-muted">{note}</span>
      </span>
    </span>
  );
}
