import { ArrowUp } from "lucide-react";
import { useRef, useState, type DragEvent, type ReactNode } from "react";

interface FileDropZoneProps {
  className: string;
  onDrop: (files: File[]) => void;
  children: ReactNode;
}

/** Aceita arquivos soltos em qualquer ponto da conversa. */
export function FileDropZone({ className, onDrop, children }: FileDropZoneProps) {
  const [isDragging, setIsDragging] = useState(false);
  /** Passar por cima de um elemento de dentro também dispara entrada e saída. */
  const depth = useRef(0);

  function track(event: DragEvent, change: number) {
    if (!event.dataTransfer.types.includes("Files")) return;
    event.preventDefault();
    depth.current = Math.max(0, depth.current + change);
    setIsDragging(depth.current > 0);
  }

  function handleDrop(event: DragEvent) {
    track(event, -depth.current);
    if (event.dataTransfer.files.length > 0) onDrop([...event.dataTransfer.files]);
  }

  return (
    <main className={`relative isolate ${className}`} onDragEnter={(event) => track(event, 1)} onDragLeave={(event) => track(event, -1)} onDragOver={(event) => track(event, 0)} onDrop={handleDrop}>
      {children}
      {isDragging && (
        <div className="pointer-events-none absolute inset-3 z-10 flex flex-col items-center justify-center rounded-panel border-2 border-ink bg-panel/95 text-center">
          <ArrowUp size={40} aria-hidden="true" />
          <p className="mt-3 font-semibold">Drop to attach</p>
          <p className="mt-1 text-detail text-ink-muted">Images, PDF and text, up to 10 MB each</p>
        </div>
      )}
    </main>
  );
}
