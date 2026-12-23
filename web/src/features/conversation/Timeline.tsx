import { useEffect, useLayoutEffect, useRef, type ReactNode } from "react";
import type { TimelineItem } from "../../domain/timeline";

/** Distância do fim em que ainda consideramos que a pessoa está acompanhando a conversa. */
const FOLLOW_DISTANCE = 80;

interface TimelineProps {
  label: string;
  items: TimelineItem[];
  renderItem: (item: TimelineItem) => ReactNode;
  hasOlder: boolean;
  isLoadingOlder: boolean;
  onLoadOlder: () => void;
}

export function Timeline({ label, items, renderItem, hasOlder, isLoadingOlder, onLoadOlder }: TimelineProps) {
  const scrollAreaRef = useRef<HTMLDivElement>(null);
  const isFollowingRef = useRef(true);
  const heightBeforeOlderRef = useRef<number | null>(null);

  // Acompanha o texto que chega, sem puxar quem subiu para ler algo antigo.
  useEffect(() => {
    const scrollArea = scrollAreaRef.current;
    if (scrollArea && isFollowingRef.current) scrollArea.scrollTop = scrollArea.scrollHeight;
  }, [items]);

  // Mantém na tela o que a pessoa estava lendo quando as mensagens antigas entram acima.
  useLayoutEffect(() => {
    const scrollArea = scrollAreaRef.current;
    if (!scrollArea || isLoadingOlder || heightBeforeOlderRef.current === null) return;
    scrollArea.scrollTop += scrollArea.scrollHeight - heightBeforeOlderRef.current;
    heightBeforeOlderRef.current = null;
  }, [isLoadingOlder, items]);

  function handleScroll() {
    const scrollArea = scrollAreaRef.current;
    if (scrollArea) isFollowingRef.current = scrollArea.scrollHeight - scrollArea.scrollTop - scrollArea.clientHeight < FOLLOW_DISTANCE;
  }

  function loadOlder() {
    heightBeforeOlderRef.current = scrollAreaRef.current?.scrollHeight ?? null;
    onLoadOlder();
  }

  return (
    <div ref={scrollAreaRef} onScroll={handleScroll} tabIndex={0} role="region" aria-label={label} className="min-h-0 flex-1 overflow-y-auto px-4 py-2">
      {hasOlder && (
        <button type="button" onClick={loadOlder} disabled={isLoadingOlder} className="mx-auto mb-4 block text-[13px] text-ink-muted underline underline-offset-2 hover:text-ink">
          {isLoadingOlder ? "Carregando" : "Ver mensagens anteriores"}
        </button>
      )}
      <ol role="log" aria-label="Mensagens" className="flex flex-col gap-3">
        {items.map((item) => (
          <li key={item.id} className="flex min-w-0 flex-col">
            {renderItem(item)}
          </li>
        ))}
      </ol>
    </div>
  );
}
