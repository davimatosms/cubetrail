import { screen, waitFor, within } from "@testing-library/react";
import { decodeModelChoice, encodeModelChoice, formatBytes } from "../../domain/models";
import { FakeError, FakeServer } from "../../test/fakeServer";
import { renderApp } from "../../test/renderApp";

it("oferece instalar o que falta e entrar com o plano", async () => {
  const server = new FakeServer().on("GET /api/ollama", { state: "not_installed" }).on("POST /api/chatgpt/login", undefined);
  const user = renderApp(server, "/configuracoes");
  expect(await screen.findByRole("button", { name: "Instalar" })).toBeInTheDocument();
  expect(await screen.findByRole("button", { name: "Instalar Ollama" })).toBeInTheDocument();
  await user.click(await screen.findByRole("button", { name: "Entrar com ChatGPT" }));
  expect(server.requests).toEqual([{ route: "POST /api/chatgpt/login", body: { other_account: false } }]);
});

it("acompanha o download e explica a falha", async () => {
  const server = new FakeServer().on("POST /api/ollama/downloads", undefined);
  const user = renderApp(server, "/configuracoes");
  await user.click(await screen.findByRole("button", { name: "Escolher" }));
  await user.click(screen.getByRole("button", { name: /llama3.2:3b/ }));
  await waitFor(() => expect(server.requests).toEqual([{ route: "POST /api/ollama/downloads", body: { model: "llama3.2:3b" } }]));
  const progress = { model: "llama3.2:3b", status: "downloading", completed_bytes: 1_000_000_000, total_bytes: 2_000_000_000 };
  server.emit("ollama.download", "", progress);
  expect(await screen.findByText(/1 GB de 2 GB/)).toBeInTheDocument();
  server.emit("ollama.download", "", { ...progress, status: "failed", error: "sem espaço" });
  expect(await screen.findByText("sem espaço")).toBeInTheDocument();
});

it("salva o modelo padrão e mostra a recusa de uma chave", async () => {
  const server = new FakeServer()
    .on("PATCH /api/settings", new FakeError(400, "invalid_field", "modelo inválido", "complex_model"))
    .on("PUT /api/providers/gemini/key", new FakeError(400, "invalid_field", "a chave foi recusada", "key"));
  const user = renderApp(server, "/configuracoes");
  const select = await screen.findByLabelText("Modelo para tarefas complexas");
  await waitFor(() => expect(within(select).getByRole("option", { name: "qwen2.5-coder:7b" })).toBeInTheDocument());
  await user.selectOptions(select, "ollama/qwen2.5-coder:7b");
  expect(await screen.findByText("modelo inválido")).toBeInTheDocument();
  expect(server.requests[0]?.body).toEqual({ complex_model: { provider: "ollama", model: "qwen2.5-coder:7b" } });

  await user.click(screen.getByText("Chaves de API"));
  await user.click(screen.getByRole("button", { name: "Adicionar chave de Google Gemini" }));
  await user.type(screen.getByLabelText("Chave de API"), "errada{Enter}");
  expect(await screen.findByText("a chave foi recusada")).toBeInTheDocument();
});

it("separa provedor e modelo só na primeira barra", () => {
  const choice = { provider: "ollama", model: "hf.co/dono/modelo:7b" };
  expect(decodeModelChoice(encodeModelChoice(choice))).toEqual(choice);
  expect(decodeModelChoice("")).toEqual({ provider: "", model: "" });
  expect([formatBytes(4_683_087_332), formatBytes(350_000_000)]).toEqual(["4,7 GB", "350 MB"]);
});

it("explica a pasta recusada e só salva a que serve", async () => {
  const server = new FakeServer()
    .on("POST /api/onboarding/project", (body: unknown) => {
      const { dir } = body as { dir: string };
      return dir === "/bom" ? { dir, valid: true, git: false } : { dir, valid: false, git: false, reason: "a pasta não existe" };
    });
  const user = renderApp(server, "/configuracoes");
  await user.click(await screen.findByRole("button", { name: "Digitar caminho" }));
  const field = screen.getByLabelText("Caminho completo");
  await user.clear(field);
  await user.type(field, "/ruim{Enter}");
  expect(await screen.findByText("a pasta não existe")).toBeInTheDocument();
  await user.clear(field);
  await user.type(field, "/bom{Enter}");
  await waitFor(() => expect(server.requests.at(-1)).toEqual({ route: "PATCH /api/settings", body: { project_dir: "/bom" } }));
});

it("mostra o limite recusado no próprio campo", async () => {
  const user = renderApp(new FakeServer().on("PATCH /api/settings", new FakeError(400, "invalid_field", "use de 1 a 50 passos", "max_steps")), "/configuracoes");
  const field = await screen.findByLabelText("Passos por turno");
  await user.clear(field);
  await user.type(field, "900{Enter}");
  expect(await screen.findByText("use de 1 a 50 passos")).toBeInTheDocument();
  expect(field).toHaveAttribute("aria-invalid", "true");
});
