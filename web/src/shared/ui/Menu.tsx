import { useCallback, useEffect, useRef, useState, type KeyboardEvent, type ReactNode } from "react";
import { animateMenu } from "../motion/enterAndLeave";

interface MenuProps {
  label: string;
  trigger: ReactNode;
  triggerClassName?: string;
  align?: "left" | "right";
  listClassName?: string;
  /** Para um botão no pé da janela. A lista não rola, para caber outra ao lado dela. */
  opensUp?: boolean;
  children: ReactNode;
}

/** Botão que abre uma lista de ações. Escolher uma delas fecha a lista. */
export function Menu({ label, trigger, triggerClassName = "", align = "left", listClassName = "w-72", opensUp = false, children }: MenuProps) {
  const [isOpen, setIsOpen] = useState(false);
  const rootRef = useRef<HTMLDivElement>(null);
  const triggerRef = useRef<HTMLButtonElement>(null);
  const listRef = useRef<HTMLDivElement>(null);
  const attachList = useCallback(
    (list: HTMLDivElement) => {
      listRef.current = list;
      const leave = animateMenu(list, align, opensUp);
      return () => {
        listRef.current = null;
        leave();
      };
    },
    [align, opensUp],
  );

  useEffect(() => {
    if (!isOpen) return;
    listRef.current?.querySelector<HTMLElement>("[role=menuitem]")?.focus();
    function closeOnOutsidePress(event: PointerEvent) {
      if (!rootRef.current?.contains(event.target as Node)) setIsOpen(false);
    }
    document.addEventListener("pointerdown", closeOnOutsidePress);
    return () => document.removeEventListener("pointerdown", closeOnOutsidePress);
  }, [isOpen]);

  function getItems(): HTMLElement[] {
    // Só a lista em que a pessoa está, porque pode haver outra dentro dela.
    const list = document.activeElement?.closest("[role=menu]") ?? listRef.current;
    return [...(list?.querySelectorAll<HTMLElement>("[role=menuitem]") ?? [])].filter((item) => item.closest("[role=menu]") === list);
  }

  function handleKeyDown(event: KeyboardEvent) {
    if (event.key === "Tab") return setIsOpen(false);
    if (event.key === "Escape") {
      event.stopPropagation();
      setIsOpen(false);
      triggerRef.current?.focus();
      return;
    }
    const step = { ArrowDown: 1, ArrowUp: -1 }[event.key];
    if (!step) return;
    event.preventDefault();
    const items = getItems();
    items.at((items.indexOf(document.activeElement as HTMLElement) + step) % items.length)?.focus();
  }

  return (
    <div ref={rootRef} className="relative min-w-0">
      <button ref={triggerRef} type="button" aria-label={label} aria-haspopup="menu" aria-expanded={isOpen} onClick={() => setIsOpen(!isOpen)} className={triggerClassName}>
        {trigger}
      </button>
      {isOpen && (
        <div
          ref={attachList}
          role="menu"
          aria-label={label}
          onKeyDown={handleKeyDown}
          onClick={() => {
            triggerRef.current?.focus(); // A opção some com a lista, e o foco se perderia.
            setIsOpen(false);
          }}
          className={`absolute z-20 ${opensUp ? "bottom-full mb-1" : "top-full mt-1 max-h-96 overflow-y-auto"} ${listClassName} max-w-[80vw] rounded-card border border-line bg-card p-1.5 shadow-float ${align === "right" ? "right-0" : "left-0"}`}
        >
          {children}
        </div>
      )}
    </div>
  );
}

interface MenuItemProps {
  onSelect: () => void;
  isCurrent?: boolean;
  isDanger?: boolean;
  children: ReactNode;
}

export function MenuItem({ onSelect, isCurrent, isDanger, children }: MenuItemProps) {
  return (
    <button
      type="button"
      role="menuitem"
      tabIndex={-1}
      aria-current={isCurrent || undefined}
      onClick={onSelect}
      className={`flex w-full items-center gap-2.5 rounded-field px-3 py-2 text-left hover:bg-selected focus-visible:bg-selected focus-visible:outline-none ${isCurrent ? "bg-selected" : ""} ${isDanger ? "text-danger" : ""}`}
    >
      {children}
    </button>
  );
}
