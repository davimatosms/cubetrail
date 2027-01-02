import type { AgentAccessory, AgentColor, Appearance } from "./agent";

export type LookPart = "head" | "face" | "neck" | "outfit" | "hand";

/** O que o pinguim veste: uma peça em cada parte. O servidor confere os mesmos nomes. */
export interface Look extends Record<LookPart, string> {
  /** A cor de uma peça. A parte que não está aqui fica com a cor de origem. */
  tints?: Partial<Record<LookPart, string>>;
}

interface Piece {
  name: string;
  /** A cor de origem. Só quem tem aceita outra cor. */
  tint?: string;
}

export const LOOK_PARTS: Record<LookPart, { name: string; pieces: Record<string, Piece> }> = {
  head: {
    name: "Head",
    pieces: {
      none: { name: "Nothing" },
      beanie: { name: "Beanie", tint: "#e5484d" },
      cap: { name: "Cap", tint: "#2f6bff" },
      trapper: { name: "Trapper hat", tint: "#8a5a3c" },
      detective: { name: "Detective hat" },
      chef: { name: "Chef hat" },
      crown: { name: "Crown" },
      beret: { name: "Beret" },
      hardhat: { name: "Hard hat" },
      gradcap: { name: "Graduation cap" },
      visor: { name: "Visor" },
      headphones: { name: "Headphones" },
    },
  },
  face: {
    name: "Face",
    pieces: { none: { name: "Nothing" }, glasses: { name: "Glasses" }, round: { name: "Round glasses" }, sunglasses: { name: "Sunglasses" }, goggles: { name: "Ski goggles", tint: "#f2f2f2" }, monocle: { name: "Monocle" } },
  },
  neck: {
    name: "Neck",
    pieces: { none: { name: "Nothing" }, scarf: { name: "Scarf", tint: "#ff8f3f" }, bandana: { name: "Bandana", tint: "#e5484d" }, tie: { name: "Tie", tint: "#2f6bff" }, badge: { name: "Badge", tint: "#2f6bff" }, bowtie: { name: "Bow tie" } },
  },
  outfit: {
    name: "Outfit",
    pieces: {
      none: { name: "Nothing" },
      hoodie: { name: "Hoodie", tint: "#4a5170" },
      puffer: { name: "Puffer jacket", tint: "#ff8f3f" },
      vest: { name: "Explorer vest", tint: "#a98d5b" },
      labcoat: { name: "Lab coat" },
      overalls: { name: "Overalls", tint: "#3f63b5" },
      suit: { name: "Suit", tint: "#252a44" },
    },
  },
  hand: {
    name: "Hand",
    pieces: {
      mug: { name: "Mug" },
      none: { name: "Nothing" },
      magnifier: { name: "Magnifier" },
      clipboard: { name: "Clipboard" },
      brush: { name: "Paintbrush", tint: "#2f6bff" },
      wrench: { name: "Wrench" },
      megaphone: { name: "Megaphone" },
    },
  },
};

export const PART_NAMES = Object.keys(LOOK_PARTS) as LookPart[];

export const TINTS: Record<string, string> = {
  "#f2f2f2": "White",
  "#252a44": "Navy",
  "#4a5170": "Slate",
  "#2f6bff": "Blue",
  "#2cc7ab": "Teal",
  "#3c9a4e": "Green",
  "#ffc22e": "Yellow",
  "#ff8f3f": "Orange",
  "#e5484d": "Red",
  "#ff86b5": "Pink",
  "#8a4fd0": "Purple",
  "#8a5a3c": "Brown",
};

/** O cachecol sem cor escolhida combina com o corpo. */
export const SCARF_COLORS: Record<AgentColor, string> = {
  lime: "#ff7a4e",
  violet: "#ffb52e",
  blue: "#ff8f3f",
  teal: "#8a4fd0",
  pink: "#3dbfae",
  red: "#ffd05c",
  ice: "#ff5a4e",
  classic: "#e5484d",
  orange: "#2f6bff",
  gold: "#8a4fd0",
  mint: "#ff86b5",
  blush: "#4a5170",
};

const PLAIN: Look = { head: "none", face: "none", neck: "scarf", outfit: "none", hand: "mug" };

export const READY_LOOKS: { name: string; color: AgentColor; look: Look }[] = [
  { name: "Explorer", color: "teal", look: { head: "trapper", face: "none", neck: "bandana", outfit: "vest", hand: "magnifier" } },
  { name: "Scientist", color: "ice", look: { head: "none", face: "round", neck: "badge", outfit: "labcoat", hand: "clipboard" } },
  { name: "Detective", color: "classic", look: { head: "detective", face: "monocle", neck: "scarf", outfit: "none", hand: "magnifier", tints: { neck: "#8a5a3c" } } },
  { name: "Skier", color: "orange", look: { head: "beanie", face: "goggles", neck: "none", outfit: "puffer", hand: "mug", tints: { head: "#2f6bff", outfit: "#2f6bff" } } },
  { name: "Builder", color: "pink", look: { head: "hardhat", face: "none", neck: "none", outfit: "overalls", hand: "wrench" } },
  { name: "Chef", color: "red", look: { head: "chef", face: "none", neck: "bandana", outfit: "none", hand: "none", tints: { neck: "#2f6bff" } } },
  { name: "Artist", color: "violet", look: { head: "beret", face: "none", neck: "scarf", outfit: "overalls", hand: "brush", tints: { neck: "#ffc22e", outfit: "#252a44" } } },
  { name: "Executive", color: "gold", look: { head: "none", face: "sunglasses", neck: "tie", outfit: "suit", hand: "none", tints: { neck: "#e5484d" } } },
  { name: "Streamer", color: "mint", look: { head: "headphones", face: "glasses", neck: "none", outfit: "hoodie", hand: "mug", tints: { outfit: "#8a4fd0" } } },
  { name: "Casual", color: "blush", look: { head: "cap", face: "none", neck: "none", outfit: "hoodie", hand: "none", tints: { head: "#252a44", outfit: "#f2f2f2" } } },
  { name: "Royal", color: "violet", look: { head: "crown", face: "none", neck: "bowtie", outfit: "suit", hand: "none", tints: { outfit: "#8a4fd0" } } },
  { name: "Simple", color: "blue", look: PLAIN },
];

/** As peças de um agente que ainda só tem o acessório. */
export function findLook({ accessory, look }: Appearance): Look {
  if (look) return look;
  if (accessory === "glasses") return { ...PLAIN, face: accessory };
  if (accessory === "bowtie") return { ...PLAIN, neck: accessory };
  if (accessory === "megaphone") return { ...PLAIN, hand: accessory };
  return { ...PLAIN, head: accessory };
}

/** O mais parecido entre os acessórios antigos, para o desenho plano. */
export function findAccessory({ accessory, look }: Appearance): AgentAccessory {
  if (!look) return accessory;
  if (look.head === "beret" || look.head === "hardhat" || look.head === "gradcap" || look.head === "visor" || look.head === "headphones") return look.head;
  if (look.face === "glasses" || look.face === "round" || look.face === "sunglasses") return "glasses";
  if (look.neck === "bowtie") return "bowtie";
  return look.hand === "megaphone" ? "megaphone" : "none";
}

export function wearPiece(look: Look, part: LookPart, piece: string): Look {
  return { ...look, [part]: piece, tints: { ...look.tints, [part]: undefined } };
}

export const findTint = ({ color }: Appearance, look: Look, part: LookPart) => look.tints?.[part] ?? (look[part] === "scarf" ? SCARF_COLORS[color] : LOOK_PARTS[part].pieces[look[part]]?.tint);

/** Iguais quando desenham o mesmo pinguim. */
export const buildAppearanceKey = ({ color, accessory, look }: Appearance) =>
  look ? [color, ...PART_NAMES.flatMap((part) => [look[part], look.tints?.[part] ?? ""])].join() : `${color},${accessory}`;

const CHANCES: Record<LookPart, number> = { head: 0.85, face: 0.4, neck: 0.55, outfit: 0.75, hand: 0.35 };

export function pickRandomLook(): Look {
  const tints: Look["tints"] = {};
  const look: Look = { ...PLAIN, neck: "none", tints };
  for (const part of PART_NAMES) {
    if (Math.random() > CHANCES[part]) continue;
    const pieces = LOOK_PARTS[part].pieces;
    look[part] = pickOne(Object.keys(pieces));
    if (pieces[look[part]]?.tint) tints[part] = pickOne(Object.keys(TINTS));
  }
  return look;
}

/** `list` nunca vem vazia. */
export const pickOne = <T,>(list: readonly T[]): T => list[Math.floor(Math.random() * list.length)] as T;
