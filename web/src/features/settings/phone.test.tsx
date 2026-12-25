import { screen, waitFor } from "@testing-library/react";
import { expect, it } from "vitest";
import { readPairingLink } from "../../api/relay";
import { isPhone } from "../../domain/phone";
import { FakeError, FakeServer } from "../../test/fakeServer";
import { renderApp } from "../../test/renderApp";
import { PhoneSection } from "./PhoneSection";

const host = "mac.tail1.ts.net:8443";

const off = { address: "", connected: false };

it("liga o Tailscale, mostra o código e remove um celular", async () => {
  const phones = [{ id: "p1", name: "My phone", created_at: "2026-01-02T12:00:00Z", connected: false }];
  const server = new FakeServer()
    .on("GET /api/phone", { host: "", phones: [], relay: off })
    .on("PUT /api/phone", { host, phones, relay: off })
    .on("POST /api/phone/code", { code: "ABCD2345", url: `https://${host}/pair`, expires_at: "2026-01-02T12:05:00Z" })
    .on("DELETE /api/phones/p1", undefined);
  const user = renderApp(server, "/settings", <PhoneSection />);
  await user.click(await screen.findByRole("switch", { name: "Use Tailscale instead" }));
  server.on("GET /api/phone", { host, phones, relay: off });
  await user.click(await screen.findByRole("button", { name: "Pair a phone" }));
  expect(await screen.findByText("ABCD2345")).toBeInTheDocument();
  await user.click(await screen.findByRole("button", { name: "Remove My phone" }));
  await waitFor(() => expect(server.requests.map(({ route }) => route)).toEqual(["PUT /api/phone", "POST /api/phone/code", "DELETE /api/phones/p1"]));
});

it("liga o servidor de passagem e mostra o QR code", async () => {
  const access = { host: "", phones: [], relay: { address: "https://phone.example.com", connected: true } };
  const server = new FakeServer()
    .on("GET /api/phone", { ...access, relay: off })
    .on("PUT /api/phone/relay", access)
    .on("POST /api/phone/qr", { rows: ["10", "01"], expires_at: "2026-01-02T12:05:00Z" });
  const user = renderApp(server, "/settings", <PhoneSection />);
  await user.type(await screen.findByRole("textbox", { name: "Relay address" }), "https://phone.example.com");
  await user.click(screen.getByRole("button", { name: "Connect" }));
  server.on("GET /api/phone", access);
  await user.click(await screen.findByRole("button", { name: "Show QR code" }));
  expect((await screen.findByRole("img", { name: "QR code to pair a phone" })).querySelector("path")).toHaveAttribute("d", "M4 4h1v1h-1zM5 5h1v1h-1z");
  expect(server.requests[0]).toEqual({ route: "PUT /api/phone/relay", body: { address: "https://phone.example.com" } });
});

it("lê o endereço do QR code e recusa um incompleto", () => {
  const secret = "A".repeat(43);
  expect(readPairingLink(`#room.phone.${secret}`)).toEqual({ room: "room", id: "phone", secret });
  expect(["", "#room.phone", "#room.phone.short", `#room.phone.${secret}.more`].map(readPairingLink)).toEqual([null, null, null, null]);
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
