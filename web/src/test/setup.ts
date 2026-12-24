import "@testing-library/jest-dom/vitest";
import { cleanup } from "@testing-library/react";

// O jsdom ainda não abre <dialog>.
HTMLDialogElement.prototype.showModal ??= function (this: HTMLDialogElement) {
  this.open = true;
};
HTMLDialogElement.prototype.close ??= function (this: HTMLDialogElement) {
  this.open = false;
};

// Nem rola a tela, porque não a desenha. Devolve uma promessa, como o Chrome.
Element.prototype.scrollIntoView ??= () => Promise.resolve();

// Sem desenho, nada muda de tamanho.
globalThis.ResizeObserver ??= class {
  observe() {}
  unobserve() {}
  disconnect() {}
};

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});
