import { useEffect, useLayoutEffect, useRef, type ReactNode } from "react";
import type { ConversationItem } from "../../domain/timeline";
import { enterMessage } from "../../shared/motion/enterAndLeave";

/** Distância do fim em que ainda consideramos que a pessoa está acompanhando a conversa. */
const FOLLOW_DISTANCE = 80;

interface TimelineProps {
  label: string;
  items: ConversationItem[];
  /** Antes disso, o que chega é histórico e aparece parado. */
  isHistoryLoaded: boolean;
  /** Item para mostrar no lugar do fim da conversa. */
  requestedId: string | undefined;
  /** Muda a cada pedido, para o mesmo item poder ser pedido de novo. */
  requestKey: string;
  renderItem: (item: ConversationItem) => ReactNode;
  hasOlder: boolean;
  isLoadingOlder: boolean;
  onLoadOlder: () => void;
}

export function Timeline({ label, items, isHistoryLoaded, requestedId, requestKey, renderItem, hasOlder, isLoadingOlder, onLoadOlder }: TimelineProps) {
  const scrollAreaRef = useRef<HTMLDivElement>(null);
  const listRef = useRef<HTMLOListElement>(null);
  const knownIdsRef = useRef<Set<string> | null>(null);
  const requestedRef = useRef<HTMLLIElement>(null);
  const isFollowingRef = useRef(true);
  const heightBeforeOlderRef = useRef<number | null>(null);

  // Acompanha o texto que chega, sem puxar quem subiu para ler algo antigo.
  useEffect(() => {
    const scrollArea = scrollAreaRef.current;
    if (scrollArea && isFollowingRef.current) scrollArea.scrollTop = scrollArea.scrollHeight;
  }, [items]);

  // Os painéis acima do campo de texto encolhem a conversa sem chegar mensagem nova.
  useEffect(() => {
    const scrollArea = scrollAreaRef.current;
    if (!scrollArea) return;
    const observer = new ResizeObserver(() => {
      if (isFollowingRef.current) scrollArea.scrollTop = scrollArea.scrollHeight;
    });
    observer.observe(scrollArea);
    return () => observer.disconnect();
  }, []);

  useLayoutEffect(() => {
    if (!isHistoryLoaded) return;
    const known = knownIdsRef.current;
    // Os três pontos podem aparecer antes da mensagem que a pessoa enviou, e ficam sempre no fim.
    knownIdsRef.current = new Set(items.filter(({ type }) => type !== "thinking").map(({ id }) => id));
    if (!known) return;
    const lastKnown = items.findLastIndex(({ id }) => known.has(id));
    items.forEach((item, i) => {
      const element = listRef.current?.children[i];
      if (i > lastKnown && item.type !== "thinking" && element instanceof HTMLElement) enterMessage(element, item.type === "approval");
    });
  }, [items, isHistoryLoaded]);

  // Mantém na tela o que a pessoa estava lendo quando as mensagens antigas entram acima.
  useLayoutEffect(() => {
    const scrollArea = scrollAreaRef.current;
    if (!scrollArea || isLoadingOlder || heightBeforeOlderRef.current === null) return;
    scrollArea.scrollTop += scrollArea.scrollHeight - heightBeforeOlderRef.current;
    heightBeforeOlderRef.current = null;
  }, [isLoadingOlder, items]);

  useEffect(() => {
    const scrollArea = scrollAreaRef.current;
    if (!requestedId || !requestedRef.current || !scrollArea) return;
    isFollowingRef.current = false;
    // scrollIntoView rolaria também a página em volta.
    const item = requestedRef.current.getBoundingClientRect();
    const area = scrollArea.getBoundingClientRect();
    scrollArea.scrollTop += item.top + item.height / 2 - (area.top + area.height / 2);
  }, [requestedId, requestKey]);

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
        <button type="button" onClick={loadOlder} disabled={isLoadingOlder} className="mx-auto mb-4 block text-detail text-ink-muted underline underline-offset-2 hover:text-ink">
          {isLoadingOlder ? "Loading" : "Show earlier messages"}
        </button>
      )}
      <ol ref={listRef} role="log" aria-label="Messages" className="flex flex-col gap-3">
        {items.map((item) => (
          <li key={item.id} ref={item.id === requestedId ? requestedRef : undefined} className={`flex min-w-0 flex-col ${item.id === requestedId ? "found-message" : ""}`}>
            {renderItem(item)}
          </li>
        ))}
      </ol>
    </div>
  );
}
