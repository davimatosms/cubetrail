/** Cada corpo: o pinguim, a asa, e o cenário atrás dele. */
export const BODIES: Record<string, { name: string; body: string; wing: string; scarf: string; sky: string; horizon: string; rock: string; isNew?: boolean }> = {
  blue: { name: "Blue", body: "#3a92ff", wing: "#1656d6", scarf: "#ff8f3f", sky: "#7f9dff", horizon: "#a9c2ff", rock: "#6f93ff" },
  violet: { name: "Violet", body: "#8a78ff", wing: "#5540d8", scarf: "#ffb52e", sky: "#e58fc6", horizon: "#f3b4d2", rock: "#8f86ff" },
  teal: { name: "Teal", body: "#2cc7ab", wing: "#0c8474", scarf: "#8a4fd0", sky: "#7fd9b8", horizon: "#b6efd6", rock: "#7fc4c0" },
  pink: { name: "Pink", body: "#ff86b5", wing: "#d84486", scarf: "#3dbfae", sky: "#e79bd8", horizon: "#f7bfe0", rock: "#e58fd0" },
  lime: { name: "Lime", body: "#8ccf2e", wing: "#4f8f10", scarf: "#ff7a4e", sky: "#b9e07a", horizon: "#def2b0", rock: "#8fc7a0" },
  red: { name: "Red", body: "#f2665a", wing: "#b9322b", scarf: "#ffd05c", sky: "#ffa58f", horizon: "#ffd0b8", rock: "#e08a94" },
  ice: { name: "Ice", body: "#aebfee", wing: "#5f78b8", scarf: "#ff5a4e", sky: "#a9bcf5", horizon: "#d6e0ff", rock: "#9fb2e8" },
  classic: { name: "Classic", body: "#323a58", wing: "#1b2138", scarf: "#e5484d", sky: "#8fa6d8", horizon: "#cfdcf6", rock: "#8ba0d0", isNew: true },
  orange: { name: "Orange", body: "#ff9440", wing: "#d15c10", scarf: "#2f6bff", sky: "#ffb37a", horizon: "#ffdcb8", rock: "#e8a184", isNew: true },
  gold: { name: "Gold", body: "#f5c02f", wing: "#b98206", scarf: "#8a4fd0", sky: "#f7cf7a", horizon: "#fdebbd", rock: "#dcb98a", isNew: true },
  mint: { name: "Mint", body: "#9be8c8", wing: "#45a884", scarf: "#ff86b5", sky: "#9fe3d8", horizon: "#d5f6ec", rock: "#8fcfd0", isNew: true },
  blush: { name: "Blush", body: "#f7bccb", wing: "#cf7f97", scarf: "#4a5170", sky: "#f3b6c8", horizon: "#fddfe6", rock: "#d9a2c0", isNew: true },
};
