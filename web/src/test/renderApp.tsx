import type { ReactNode } from "react";
import { render } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter } from "react-router";
import { App } from "../App";
import { AppProviders } from "../AppProviders";
import type { FakeServer } from "./fakeServer";

export function renderApp(server: FakeServer, path: string, screen: ReactNode = <App />) {
  server.install();
  render(
    <AppProviders>
      <MemoryRouter initialEntries={[path]}>
        {screen}
      </MemoryRouter>
    </AppProviders>,
  );
  return userEvent.setup();
}
