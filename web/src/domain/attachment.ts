export interface Attachment {
  id: string;
  name: string;
  media_type: string;
  size: number;
}

/** Um arquivo feito por um agente, com a conversa em que ele está. */
export interface CreatedFile extends Attachment {
  agent_id: string;
  owner_id: string;
  thread_id: string;
  created_at: string;
}

export type FileKind = "image" | "pdf" | "markdown" | "html" | "text";

/** O servidor confere o tipo pelo conteúdo. O nome só separa os textos, que ele trata como iguais. */
export function getFileKind({ name, media_type }: Pick<Attachment, "name" | "media_type">): FileKind {
  if (isImage(media_type)) return "image";
  if (media_type === "application/pdf") return "pdf";
  if (/\.(md|markdown)$/i.test(name)) return "markdown";
  return /\.html?$/i.test(name) ? "html" : "text";
}

const KIND_LABELS: Record<FileKind, string> = { image: "Image", pdf: "PDF", markdown: "Markdown", html: "Web page", text: "Text" };

export function describeAttachment(attachment: Attachment): string {
  return `${KIND_LABELS[getFileKind(attachment)]}, ${formatSize(attachment.size)}`;
}

export interface Vision {
  model: string;
  images: boolean;
  pdfs: boolean;
}

export const MAX_ATTACHMENTS = 10;
const MAX_ATTACHMENT_BYTES = 10 * 1024 * 1024;

export function isImage(mediaType: string): boolean {
  return ["image/png", "image/jpeg", "image/gif", "image/webp"].includes(mediaType);
}

/** Confere antes de enviar o que já dá para saber. O tipo de verdade, o servidor confere pelo conteúdo. */
export function addFiles(current: File[], added: File[]): { files: File[]; problem: string | null } {
  const tooLarge = added.find(({ size }) => size > MAX_ATTACHMENT_BYTES);
  const files = [...current, ...added.filter(({ size }) => size <= MAX_ATTACHMENT_BYTES)];
  if (files.length > MAX_ATTACHMENTS) return { files: files.slice(0, MAX_ATTACHMENTS), problem: `Send up to ${MAX_ATTACHMENTS} files at a time.` };
  return { files, problem: tooLarge ? `${tooLarge.name} is larger than 10 MB.` : null };
}

export function describeFile(mediaType: string, size: number): string {
  const kind = mediaType === "application/pdf" ? "PDF" : mediaType.startsWith("image/") ? "Image" : "Text";
  return `${kind}, ${formatSize(size)}`;
}

function formatSize(size: number): string {
  return size < 1024 * 1024 ? `${Math.max(1, Math.round(size / 1024))} KB` : `${(size / 1024 / 1024).toFixed(1)} MB`;
}

export function describeBlindness(files: File[], vision: Vision | undefined, agentName: string): string | null {
  if (!vision) return null;
  const kinds = [
    !vision.images && files.some(({ type }) => type.startsWith("image/")) && "images",
    !vision.pdfs && files.some(({ type }) => type === "application/pdf") && "PDFs",
  ].filter((kind) => kind !== false);
  return kinds.length ? `${vision.model} can't open ${kinds.join(" or ")}. ${agentName} will only know that they were sent.` : null;
}
