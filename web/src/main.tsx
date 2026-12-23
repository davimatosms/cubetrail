import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { BrowserRouter } from "react-router";
import { App } from "./App";
import { createSampleWorkspace } from "./data/createSampleWorkspace";
import { WorkspaceProvider } from "./state/WorkspaceProvider";
import "./styles.css";

const rootElement = document.getElementById("root");
if (!rootElement) throw new Error("Elemento #root não encontrado no index.html");

createRoot(rootElement).render(
  <StrictMode>
    <WorkspaceProvider initialWorkspace={createSampleWorkspace(new Date())}>
      <BrowserRouter>
        <App />
      </BrowserRouter>
    </WorkspaceProvider>
  </StrictMode>,
);
