import { screen, waitFor } from "@testing-library/react";
import { expect, it } from "vitest";
import { isPhone } from "../../domain/phone";
import { FakeError, FakeServer } from "../../test/fakeServer";
import { renderApp } from "../../test/renderApp";

const host = "mac.tail1.ts.net:8443";

it("liga o acesso, mostra o código e remove um celular", async () => {
  const phones = [{ id: "p1", name: "My phone", created_at: "2026-01-02T12:00:00Z" }];
  const server = new FakeServer()
    .on("PUT /api/phone", { host, phones })
    .on("POST /api/phone/code", { code: "ABCD2345", url: `https://${host}/pair`, expires_at: "2026-01-02T12:05:00Z" })
    .on("DELETE /api/phones/p1", undefined);
  const user = renderApp(server, "/settings");
  await user.click(await screen.findByRole("switch", { name: "Access from my phone" }));
  await user.click(await screen.findByRole("button", { name: "Pair a phone" }));
  expect(await screen.findByText("ABCD2345")).toBeInTheDocument();
  await user.click(await screen.findByRole("button", { name: "Remove My phone" }));
  await waitFor(() => expect(server.requests.map(({ route }) => route)).toEqual(["PUT /api/phone", "POST /api/phone/code", "DELETE /api/phones/p1"]));
});

it("leva o celular sem acesso para a tela do código", async () => {
  const server = new FakeServer().on("GET /api/agents", new FakeError(401, "unpaired", "pair this phone")).on("POST /api/pair", undefined);
  const user = renderApp(server, "/");
  await user.type(await screen.findByRole("textbox", { name: "Code" }), "abcd2345");
  await user.click(screen.getByRole("button", { name: "Pair" }));
  await waitFor(() => expect(server.requests).toEqual([{ route: "POST /api/pair", body: { code: "abcd2345", name: "My phone" } }]));
});

it("só o próprio computador não é celular", () => {
  expect(["127.0.0.1", "localhost", "mac.tail1.ts.net"].map((name) => isPhone(name))).toEqual([false, false, true]);
});
