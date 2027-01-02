import type { AgentColor } from "../../domain/agent";

/** Desenho oficial do mascote, em uma área de 1024 x 1024. Origem: design/telas. */
export const HOOD_PATH = "M500 196C486 160 520 128 566 134C548 150 550 172 566 192C744 214 838 360 846 540C854 736 730 850 512 850C294 850 170 736 178 540C186 350 296 204 500 196Z";
export const FACE_PATH = "M512 436C462 334 330 312 236 390C130 480 120 690 190 830C260 966 400 1030 512 1030C624 1030 764 966 834 830C904 690 894 480 788 390C694 312 562 334 512 436Z";
export const EYE_PATH = "M0 -88C30 -88 48 -46 48 0C48 48 30 88 0 88C-26 88 -46 64 -46 42C-46 24 -12 20 -12 4C-12 -10 -48 -14 -48 -34C-48 -64 -28 -88 0 -88Z";
export const BEAK_PATH = "M-66 -8C-52 -46 52 -46 66 -8C72 16 22 54 0 54C-22 54 -72 16 -66 -8Z";

/** Peças dos estados. Origem: design/telas/v3/pinguim.js. */
export const HAPPY_EYE_PATH = "M-58 30C-40 -46 40 -46 58 30";
export const SAD_BROWS_PATH = "M346 420L436 384M600 384L690 420";
export const MOUTH_PATH = "M-46 10C-34 96 34 96 46 10Z";
export const WING_PATH = "M716 930C742 850 760 730 812 660C856 600 940 622 940 706C940 800 900 880 846 950C806 984 716 990 716 930Z";
export const SPARKLE_PATH = "M0 -100C15 -15 15 -15 100 0C15 15 15 15 0 100C-15 15 -15 15 -100 0C-15 -15 -15 -15 0 -100Z";

export const MASCOT_COLORS: Record<AgentColor, { light: string; dark: string; hood: string }> = {
  violet: { light: "#8B7BFF", dark: "#4A3BE0", hood: "#2A1F8F" },
  blue: { light: "#4DB5FF", dark: "#1C66EE", hood: "#0C2F86" },
  teal: { light: "#4FE0C0", dark: "#0E9C94", hood: "#075550" },
  lime: { light: "#C2EE62", dark: "#5E9E10", hood: "#2C4D06" },
  red: { light: "#FF8A80", dark: "#C93434", hood: "#6E1717" },
  pink: { light: "#FF9CC2", dark: "#D8488C", hood: "#7E1F4E" },
  ice: { light: "#C3D0F2", dark: "#6C7EB4", hood: "#2C3A66" },
  classic: { light: "#5A6690", dark: "#2A3254", hood: "#141A30" },
  orange: { light: "#FFB066", dark: "#D9651A", hood: "#7A3308" },
  gold: { light: "#FFD867", dark: "#C48E0C", hood: "#6B4A02" },
  mint: { light: "#B4F2D8", dark: "#4DB48E", hood: "#1E5F48" },
  blush: { light: "#FBD0DB", dark: "#D58AA1", hood: "#7D3F54" },
};
