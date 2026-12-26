import type { ReactNode, RefObject } from "react";

const ONE_ROW = { aspectRatio: "680 / 264", minHeight: 210, maxHeight: 340 };
const TWO_ROWS = { aspectRatio: "680 / 330", minHeight: 300, maxHeight: 480 };

interface CampFrameProps {
  frameRef: RefObject<HTMLDivElement | null>;
  hasTwoRows?: boolean;
  /** Sem 3D, o conteúdo decide a altura. */
  isFlat: boolean;
  children?: ReactNode;
}

export function CampFrame({ frameRef, hasTwoRows = false, isFlat, children }: CampFrameProps) {
  return (
    <div className="relative w-full overflow-hidden rounded-[20px] bg-linear-to-b from-[#0b1230] to-[#3a4f92]" style={isFlat ? undefined : hasTwoRows ? TWO_ROWS : ONE_ROW}>
      <div ref={frameRef} aria-hidden="true" className="absolute inset-0" />
      <div aria-hidden="true" className="absolute inset-x-0 bottom-0 h-2/5 bg-linear-to-t from-[#0e163e]/80 to-transparent" />
      {children}
    </div>
  );
}
