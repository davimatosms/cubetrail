import { useQueries } from "@tanstack/react-query";
import { useEffect, useLayoutEffect, useRef, useState, type ReactNode } from "react";
import { useAgents, usePendingApprovals, useThreads } from "../../api/conversations";
import { useLive } from "../../api/liveContext";
import { queryKeys } from "../../api/queryKeys";
import { useSettings } from "../../api/settings";
import { findIslandEntries } from "../../domain/island";
import "./island.css";
import { AnswerView, ListView, RequestView, Strip } from "./views";
import { tellMac, useMac, type MacState } from "./useMac";

const FACE_STEP = 18;
const MAX_FACES = 3;
const STRIP_RIGHT = 106;
const OPEN_WIDTH = 440;

/** A faixa em volta da câmera do Mac. Sem ninguém trabalhando, não há nada. */
export function IslandPage() {
  const mac = useMac();
  const { data: settings } = useSettings();
  useEffect(() => {
    document.documentElement.dataset.animations = (settings?.animations ?? true) ? "on" : "off";
  }, [settings?.animations]);
  return <main className="island">{mac && settings?.island ? <Island mac={mac} /> : <Hidden />}</main>;
}

function Hidden() {
  useLayoutEffect(() => tellMac({ left: 0, width: 0, height: 0 }), []);
  return null;
}

function Island({ mac }: { mac: MacState }) {
  const { isConnected } = useLive();
  const { data: agents = [] } = useAgents();
  const { data: threads = [] } = useThreads();
  const { data: approvals = [] } = usePendingApprovals();
  const finished = useQueries({ queries: threads.map(({ id }) => ({ queryKey: queryKeys.justFinished(id), queryFn: () => false, enabled: false })) });
  const finishedNow = threads.flatMap(({ id }, i) => (finished[i]?.data ? [id] : [])).join();

  // Com o mouse em cima, quem terminou não some no meio da leitura.
  const [held, setHeld] = useState("");
  if (finishedNow ? finishedNow !== held : held && !mac.isHovering) setHeld(finishedNow);

  const entries = isConnected ? findIslandEntries(agents, threads, approvals, held.split(",")) : [];
  const [first] = entries;
  const request = first?.approval;

  // Tirar o mouse de cima guarda o pedido na faixa, até a pessoa voltar.
  const [dismissedId, setDismissedId] = useState("");
  const [wasHovering, setWasHovering] = useState(mac.isHovering);
  if (mac.isHovering !== wasHovering) {
    setWasHovering(mac.isHovering);
    if (!mac.isHovering && request) setDismissedId(request.id);
  }

  if (!first) return <Hidden />;
  const isOpen = (view: ReactNode) => (
    <Shape left={OPEN_WIDTH / 2} width={OPEN_WIDTH} className="island-open rounded-b-[26px]">
      <div className="px-[22px] pb-6" style={{ paddingTop: mac.height + 10 }}>
        {view}
      </div>
    </Shape>
  );
  if (request && (mac.isHovering || (!mac.isAppActive && request.id !== dismissedId))) return isOpen(<RequestView key={request.id} entry={first} approval={request} />);
  if (entries.length === 1 && first.hasFinished && (mac.isHovering || !mac.isAppActive)) return isOpen(<AnswerView entry={first} />);
  if (mac.isHovering) return isOpen(<ListView entries={entries} />);

  const left = 44 + (Math.min(entries.length, MAX_FACES) - 1) * FACE_STEP + mac.notch / 2;
  return (
    <Shape left={left} width={left + mac.notch / 2 + STRIP_RIGHT} height={mac.height} className="rounded-b-xl">
      <Strip entries={entries} maxFaces={MAX_FACES} faceStep={FACE_STEP} />
    </Shape>
  );
}

interface ShapeProps {
  left: number;
  width: number;
  /** Sem ela, o conteúdo decide. */
  height?: number;
  className: string;
  children: ReactNode;
}

/** A janela do Mac tem sempre o tamanho do desenho, para não cobrir os cliques em volta. */
function Shape({ left, width, height, className, children }: ShapeProps) {
  const ref = useRef<HTMLDivElement>(null);
  useLayoutEffect(() => {
    const shape = ref.current;
    if (!shape) return;
    const report = () => tellMac({ left, width, height: shape.offsetHeight });
    report();
    const observer = new ResizeObserver(report);
    observer.observe(shape);
    return () => observer.disconnect();
  }, [left, width, height]);
  return (
    <div ref={ref} className={`island-shape ${className}`} style={{ width, height }}>
      {children}
    </div>
  );
}
