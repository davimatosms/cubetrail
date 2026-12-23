import { defineConfig } from "vite";

/** Endereço público, com barra no fim. Quem publica em outro lugar define SITE_URL. */
const SITE_URL = process.env.SITE_URL ?? "https://davimatosms.github.io/cubetrail/";

export default defineConfig({
  // Caminhos relativos: a página funciona na raiz de um domínio ou dentro de uma pasta.
  base: "./",
  plugins: [{ name: "site-url", transformIndexHtml: (html) => html.replaceAll("__SITE_URL__", SITE_URL) }],
});
