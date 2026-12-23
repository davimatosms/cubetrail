import tailwindcss from "@tailwindcss/vite";
import react from "@vitejs/plugin-react";
import { defineConfig } from "vitest/config";

const SERVER = "http://127.0.0.1:4823";

export default defineConfig({
  plugins: [react(), tailwindcss()],
  // Em desenvolvimento, rode o servidor com -dev-origin http://localhost:5173.
  server: { proxy: { "/api": { target: SERVER, changeOrigin: true, ws: true }, "/auth": { target: SERVER, changeOrigin: true } } },
  test: { environment: "jsdom", globals: true, setupFiles: "./src/test/setup.ts" },
});
