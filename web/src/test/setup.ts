import "@testing-library/jest-dom/vitest";
import { cleanup } from "@testing-library/react";

// O jsdom ainda não abre <dialog>. Como no navegador, o foco vai para o primeiro elemento.
HTMLDialogElement.prototype.showModal ??= function (this: HTMLDialogElement) {
  this.open = true;
  this.querySelector<HTMLElement>("button, input, textarea, select")?.focus();
};
HTMLDialogElement.prototype.close ??= function (this: HTMLDialogElement) {
  this.open = false;
};

// Nem rola a tela, porque não a desenha. Devolve uma promessa, como o Chrome.
Element.prototype.scrollIntoView ??= () => Promise.resolve();

// Nem desenha: sem 3D, as telas usam o pinguim plano.
HTMLCanvasElement.prototype.getContext = () => null;
globalThis.matchMedia ??= () => Object.assign(new EventTarget(), { matches: false }) as MediaQueryList;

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
