const FILES = import.meta.glob<string>(["./**/*.tsx", "!./**/*.test.tsx"], { query: "?raw", import: "default", eager: true });

// Valores soltos e nomes do Tailwind que a escala apagou: sem este teste, a classe some sem aviso.
const OFF_SCALE = [
  /(?<![\w-])(?:text|p[xytblr]?|m[xytblr]?|gap(?:-[xy])?)-\[[\d.]+(?:px|rem)\]/g,
  /(?<![\w-])rounded(?:-[trbl]{1,2})?(?:-(?:xs|sm|md|lg|xl|[2-4]xl|\[[^\]]+\]))?(?![\w-])/g,
  /(?<![\w-])text-(?:xs|sm|base|lg|[2-9]?xl)(?![\w-])/g,
  /(?<![\w-])(?:text-)?shadow-(?:2xs|xs|sm|md|lg|xl|2xl|\[[^\]]+\])/g,
];

it("texto, cantos, sombras e espaços saem da escala de styles.css", () => {
  const found = Object.entries(FILES).flatMap(([file, source]) =>
    [...source.matchAll(/"[^"\n]*"|`[^`]*`/g)].flatMap(([text]) => OFF_SCALE.flatMap((pattern) => text.match(pattern) ?? []).map((name) => `${file}: ${name}`)),
  );
  expect(Object.keys(FILES).length).toBeGreaterThan(50);
  expect(found).toEqual([]);
});
