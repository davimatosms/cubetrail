import { screen, waitFor, within } from "@testing-library/react";
import { decodeModelChoice, encodeModelChoice, formatBytes } from "../../domain/models";
import { FakeError, FakeServer } from "../../test/fakeServer";
import { renderApp } from "../../test/renderApp";

it("oferece instalar o que falta e entrar com o plano", async () => {
  const server = new FakeServer().on("GET /api/ollama", { state: "not_installed" }).on("POST /api/chatgpt/login", undefined);
  const user = renderApp(server, "/settings");
  expect(await screen.findByRole("button", { name: "Install" })).toBeInTheDocument();
  expect(await screen.findByText("Install Ollama")).not.toBeVisible();
  await user.click(screen.getByText("Local models"));
  expect(screen.getByRole("button", { name: "Install Ollama" })).toBeVisible();
  await user.click(await screen.findByRole("button", { name: "Sign in with ChatGPT" }));
  expect(server.requests).toEqual([{ route: "POST /api/chatgpt/login", body: { other_account: false } }]);
});

it("acompanha o download e explica a falha", async () => {
  const server = new FakeServer().on("POST /api/ollama/downloads", undefined);
  const user = renderApp(server, "/settings");
  await user.click(await screen.findByRole("button", { name: "Choose" }));
  await user.click(screen.getByRole("button", { name: /llama3.2:3b/ }));
  await waitFor(() => expect(server.requests).toEqual([{ route: "POST /api/ollama/downloads", body: { model: "llama3.2:3b" } }]));
  const progress = { model: "llama3.2:3b", status: "downloading", completed_bytes: 1_000_000_000, total_bytes: 2_000_000_000 };
  server.emit("ollama.download", "", progress);
  expect(await screen.findByText(/1 GB of 2 GB/)).toBeInTheDocument();
  server.emit("ollama.download", "", { ...progress, status: "failed", error: "no space left" });
  expect(await screen.findByText("no space left")).toBeInTheDocument();
});

it("salva o modelo padrão e mostra a recusa de uma chave", async () => {
  const server = new FakeServer()
    .on("PATCH /api/settings", new FakeError(400, "invalid_field", "invalid model", "complex_model"))
    .on("PUT /api/providers/gemini/key", new FakeError(400, "invalid_field", "the key was refused", "key"));
  const user = renderApp(server, "/settings");
  const select = await screen.findByLabelText("Model for complex tasks");
  await waitFor(() => expect(within(select).getByRole("option", { name: "qwen2.5-coder:7b" })).toBeInTheDocument());
  await user.selectOptions(select, "ollama/qwen2.5-coder:7b");
  expect(await screen.findByText("invalid model")).toBeInTheDocument();
  expect(server.requests[0]?.body).toEqual({ complex_model: { provider: "ollama", model: "qwen2.5-coder:7b" } });

  await user.click(screen.getByText("API keys"));
  await user.click(screen.getByRole("button", { name: "Add Google Gemini key" }));
  await user.type(screen.getByLabelText("API key"), "errada{Enter}");
  expect(await screen.findByText("the key was refused")).toBeInTheDocument();
});

it("oferece os modelos do plano e os da chave de API", async () => {
  const server = new FakeServer()
    .on("GET /api/claude-code", { installed: true, signed_in: true, plan: "pro" })
    .on("GET /api/claude-code/models", { models: [{ name: "opus", label: "Claude Opus" }] })
    .on("GET /api/providers", { providers: [{ id: "gemini", name: "Google Gemini", connected: true }] })
    .on("GET /api/providers/gemini/models", { models: ["gemini-pro"] })
    .on("PATCH /api/settings", new FakeError(400, "invalid_field", "invalid model", "complex_model"));
  const user = renderApp(server, "/settings");
  const select = await screen.findByLabelText("Model for complex tasks");
  expect(await within(select).findByRole("option", { name: "gemini-pro" })).toHaveValue("gemini/gemini-pro");
  await within(select).findByRole("option", { name: "Claude Opus" });
  await user.selectOptions(select, "Claude Opus");
  await waitFor(() => expect(server.requests[0]?.body).toEqual({ complex_model: { provider: "claude-code", model: "opus" } }));
});

it("separa provedor e modelo só na primeira barra", () => {
  const choice = { provider: "ollama", model: "hf.co/dono/modelo:7b" };
  expect(decodeModelChoice(encodeModelChoice(choice))).toEqual(choice);
  expect(decodeModelChoice("")).toEqual({ provider: "", model: "" });
  expect([formatBytes(4_683_087_332), formatBytes(350_000_000)]).toEqual(["4.7 GB", "350 MB"]);
});

it("explica a pasta recusada e só salva a que serve", async () => {
  const server = new FakeServer()
    .on("POST /api/onboarding/project", (body: unknown) => {
      const { dir } = body as { dir: string };
      return dir === "/bom" ? { dir, valid: true, git: false } : { dir, valid: false, git: false, reason: "the folder does not exist" };
    });
  const user = renderApp(server, "/settings");
  await user.click(await screen.findByRole("button", { name: "Type the path" }));
  const field = screen.getByLabelText("Full path");
  await user.clear(field);
  await user.type(field, "/ruim{Enter}");
  expect(await screen.findByText("the folder does not exist")).toBeInTheDocument();
  await user.clear(field);
  await user.type(field, "/bom{Enter}");
  await waitFor(() => expect(server.requests.at(-1)).toEqual({ route: "PATCH /api/settings", body: { project_dir: "/bom" } }));
});

it("mostra o limite recusado no próprio campo", async () => {
  const user = renderApp(new FakeServer().on("PATCH /api/settings", new FakeError(400, "invalid_field", "use 1 to 50 steps", "max_steps")), "/settings");
  const field = await screen.findByLabelText("Steps per turn");
  await user.clear(field);
  await user.type(field, "900{Enter}");
  expect(await screen.findByText("use 1 to 50 steps")).toBeInTheDocument();
  expect(field).toHaveAttribute("aria-invalid", "true");
});

it("mostra, cria e remove regras de permissão", async () => {
  const server = new FakeServer()
    .on("GET /api/permission-rules", {
      rules: [
        { id: "r1", agent_id: "coder", app: "", kind: "", pattern: "npm test", effect: "allow", created_at: "2026-01-01T12:00:00Z" },
        { id: "r3", agent_id: "coder", app: "", kind: "site", pattern: "docs.example.com", effect: "allow", created_at: "2026-01-01T12:00:00Z" },
        { id: "r2", agent_id: "", app: "", kind: "", pattern: "curl *", effect: "deny", created_at: "2026-01-01T12:00:00Z" },
      ],
    })
    .on("POST /api/permission-rules", undefined)
    .on("DELETE /api/permission-rules/r1", undefined);
  const user = renderApp(server, "/settings");
  expect(await screen.findByText("Coder can run without asking")).toBeInTheDocument();
  expect(screen.getByText("No agent can run")).toBeInTheDocument();
  await user.selectOptions(screen.getByLabelText("What the rule does"), "allow");
  await user.type(screen.getByLabelText("Command"), "npm run *{Enter}");
  await waitFor(() => expect(screen.getByLabelText("Command")).toHaveValue(""));
  expect(screen.getByText("Coder can read this site without asking")).toBeInTheDocument();
  await user.selectOptions(screen.getByLabelText("What the rule covers"), "site");
  await user.type(screen.getByLabelText("Site"), "*.example.com{Enter}");
  await waitFor(() => expect(screen.getByLabelText("Site")).toHaveValue(""));
  await user.click(screen.getByRole("button", { name: "Remove rule npm test" }));
  expect(server.requests).toEqual([
    { route: "POST /api/permission-rules", body: { agent_id: "", kind: "", pattern: "npm run *", effect: "allow" } },
    { route: "POST /api/permission-rules", body: { agent_id: "", kind: "site", pattern: "*.example.com", effect: "allow" } },
    { route: "DELETE /api/permission-rules/r1", body: undefined },
  ]);
});

it("diz quais regras do projeto os agentes seguem", async () => {
  const project = { dir: "/projeto", valid: true, git: true, rules_files: ["AGENTS.md", "web/CLAUDE.md"] };
  const server = new FakeServer().on("GET /api/onboarding", { done: true, project, ready_providers: ["ollama"], missing: [] });
  renderApp(server, "/settings");
  expect(await screen.findByText("Agents follow AGENTS.md, web/CLAUDE.md")).toBeInTheDocument();
});

it("edita a memória da equipe", async () => {
  const server = new FakeServer().on("GET /api/memory", { content: "- Uses tabs" }).on("PUT /api/memory", { content: "- Uses tabs!" });
  const user = renderApp(server, "/settings");
  const field = await screen.findByLabelText("What every agent knows");
  expect(field).toHaveValue("- Uses tabs");
  await user.type(field, "!");
  await user.click(screen.getByRole("button", { name: "Save memory" }));
  await waitFor(() => expect(server.requests).toEqual([{ route: "PUT /api/memory", body: { content: "- Uses tabs!" } }]));
});

const URL_DO_SITE = "https://cubetrail.vercel.app/";
const comVersao = (canInstall: boolean, stage = "", server = new FakeServer()) =>
  server.on("GET /api/version", { version: "0.1.0", newer: { version: "0.2.0", url: URL_DO_SITE, can_install: canInstall }, update: { stage, done: 9_000_000, total: 20_000_000 } });

it("mostra a versão instalada e leva ao site quando esta cópia não se atualiza", async () => {
  renderApp(comVersao(false), "/settings");
  expect(await screen.findByRole("link", { name: "New version Download 0.2.0" })).toHaveAttribute("href", URL_DO_SITE);
  expect(screen.getByText(/CubeTrail 0\.1\.0/)).toBeInTheDocument();
});

it("baixa a versão nova só depois do clique", async () => {
  const server = comVersao(true).on("POST /api/version/download", undefined);
  const user = renderApp(server, "/settings");
  const button = await screen.findByRole("button", { name: "New version Update to 0.2.0" });
  expect(server.requests).toEqual([]);
  comVersao(true, "downloading", server);
  await user.click(button);
  expect(await screen.findByText("9 of 20 MB")).toBeInTheDocument();
  expect(screen.getByRole("progressbar", { name: "Downloading 0.2.0" })).toHaveAttribute("aria-valuenow", "45");
  expect(server.requests.map(({ route }) => route)).toEqual(["POST /api/version/download"]);
});

it("reinicia sem perguntar quando nenhum agente trabalha", async () => {
  const server = comVersao(true, "ready").on("POST /api/version/install", undefined);
  const user = renderApp(server, "/settings");
  await user.click(await screen.findByRole("button", { name: "Restart to update 0.2.0 is ready" }));
  await waitFor(() => expect(server.requests).toEqual([{ route: "POST /api/version/install", body: { now: false } }]));
});

it("pergunta antes de interromper um agente", async () => {
  const server = comVersao(true, "waiting").on("POST /api/version/install", undefined);
  const user = renderApp(server, "/settings");
  await user.click(await screen.findByRole("button", { name: "Restart to update Waiting for the agents" }));
  expect(server.requests).toEqual([]);
  await user.click(screen.getByRole("button", { name: "Restart now" }));
  await waitFor(() => expect(server.requests).toEqual([{ route: "POST /api/version/install", body: { now: true } }]));
});

it("não deixa pedir outra troca enquanto o app reinicia", async () => {
  const server = comVersao(true, "restarting");
  const user = renderApp(server, "/settings");
  const button = await screen.findByRole("button", { name: "Restart to update 0.2.0 is ready" });
  expect(button).toHaveAttribute("aria-disabled", "true");
  await user.click(button);
  expect(server.requests).toEqual([]);
});

it("oferece o site quando a atualização falha", async () => {
  renderApp(comVersao(true, "failed"), "/settings");
  expect(await screen.findByRole("link", { name: "Update failed Download from the site" })).toHaveAttribute("href", URL_DO_SITE);
});

it("mantém o revisor automático desligado até a pessoa escolher um modelo", async () => {
  renderApp(new FakeServer(), "/settings");
  expect(await screen.findByRole("combobox", { name: "Model of the reviewer" })).toHaveDisplayValue("Off");
});

it("mostra os hooks do projeto e confia só no conteúdo visto", async () => {
  const project = { file: ".cubetrail/hooks.json", status: "untrusted", digest: "abc", error: "", hooks: [{ id: "h1", moment: "before", tool: "*", command: "./check.sh" }] };
  const server = new FakeServer().on("GET /api/hooks", { hooks: [], project }).on("PUT /api/project-hooks/trust", undefined);
  const user = renderApp(server, "/settings");
  expect(await screen.findByText("./check.sh")).toBeInTheDocument();
  await user.click(screen.getByRole("button", { name: "Trust these hooks" }));
  expect(server.requests).toEqual([{ route: "PUT /api/project-hooks/trust", body: { digest: "abc" } }]);
});

it("desliga as animações do app inteiro e guarda a escolha", async () => {
  const server = new FakeServer();
  const user = renderApp(server, "/settings");
  const animations = await screen.findByRole("switch", { name: "Animations" });
  expect(animations).toBeChecked();
  expect(document.documentElement).toHaveAttribute("data-animations", "on");
  await user.click(animations);
  await waitFor(() => expect(document.documentElement).toHaveAttribute("data-animations", "off"));
  expect(server.requests).toEqual([{ route: "PATCH /api/settings", body: { animations: false } }]);
});
