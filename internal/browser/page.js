// Runs in a world of its own: the page cannot see or change what is here.
(() => {
  const clean = (text) => (text || "").replace(/\s+/g, " ").trim();
  const isVisible = (element) => {
    const box = element.getBoundingClientRect();
    return box.width > 0 && box.height > 0 && getComputedStyle(element).visibility !== "hidden";
  };
  // What is inside these areas can be something the person typed, so it never leaves the page.
  const EDITABLE = '[contenteditable=""],[contenteditable=true i],[contenteditable=plaintext-only i]';
  const isAllEditable = () => document.designMode === "on";
  const isPrivate = (element) => isAllEditable() || Boolean(element && element.closest(EDITABLE));
  const isShown = (text) => {
    const range = document.createRange();
    range.selectNodeContents(text);
    return range.getClientRects().length > 0 && getComputedStyle(text.parentElement).visibility === "visible";
  };
  // Goes around the areas instead of hiding them: the styles of the page could show them again.
  const textOf = (element) => {
    if (isPrivate(element)) return "";
    if ("innerText" in element && !element.querySelector(EDITABLE)) return element.innerText;
    const keepsSpaces = getComputedStyle(element).whiteSpace.startsWith("pre");
    let text = "";
    for (const child of element.childNodes) {
      if (child.nodeType === Node.TEXT_NODE && isShown(child)) text += keepsSpaces ? child.data : child.data.replace(/\s+/g, " ");
      if (child.nodeType !== Node.ELEMENT_NODE) continue;
      const { display } = getComputedStyle(child);
      if (display === "none" || display === "") continue;
      const edge = display === "table-cell" ? "\t" : /^(inline|contents|ruby)/.test(display) ? "" : "\n";
      text += child.matches("br") ? "\n" : edge + textOf(child) + edge;
    }
    return text;
  };
  const describe = (element) => {
    if (isPrivate(element.parentElement)) return ""; // The name of the area itself comes from the page.
    const label = element.getAttribute("aria-label") || (element.labels && element.labels[0] && textOf(element.labels[0]));
    const text = element.matches("input[type=submit],input[type=button]") ? element.value : element.matches("input,select,textarea") ? "" : textOf(element);
    return clean(label || text || element.placeholder || element.title || element.name).slice(0, 120);
  };
  const kindOf = (element) => {
    if (element === document.body && isAllEditable()) return "field";
    if (element.matches("a")) return "link";
    if (element.matches("select")) return "choice";
    if (element.matches("input[type=password]")) return "password field";
    if (element.matches("input[type=checkbox],input[type=radio]")) return "checkbox";
    if (element.matches(`input:not([type=submit]):not([type=button]):not([type=image]),textarea,${EDITABLE}`)) return "field";
    return "button";
  };
  // Only tells whether there is something: it can be private, such as a code or a card number.
  const stateOf = (element) => {
    const kind = kindOf(element);
    if (kind === "checkbox") return element.checked ? " (checked)" : " (not checked)";
    if (kind !== "field" && kind !== "password field") return "";
    return (element.matches("input,textarea") ? element.value : element.innerText.trim()) ? " (filled)" : " (empty)";
  };
  globalThis.cubetrail = {
    elements: [],
    read() {
      this.elements = [...document.querySelectorAll(`a[href],button,input:not([type=hidden]),select,textarea,[role=button],${EDITABLE}${isAllEditable() ? ",body" : ""}`)].filter(isVisible).slice(0, 200);
      const lines = this.elements.map((element, index) => `[${index + 1}] ${kindOf(element)}: ${describe(element) || "no name"}${stateOf(element)}${element.matches("a") && !isPrivate(element) ? ` (${element.href.slice(0, 300)})` : ""}`);
      return { title: document.title, url: location.href, text: (document.body ? textOf(document.body) : "").replace(/\n{3,}/g, "\n\n"), elements: lines };
    },
    find(number) {
      const element = this.elements[number - 1];
      if (!element || !element.isConnected) return null;
      return { kind: kindOf(element), name: describe(element), host: location.hostname };
    },
    target(number) {
      const element = this.elements[number - 1];
      element.scrollIntoView({ block: "center", behavior: "instant" });
      const box = element.getBoundingClientRect();
      const x = box.x + box.width / 2, y = box.y + box.height / 2;
      const top = document.elementFromPoint(x, y);
      return { x, y, covered: !top || !(element.contains(top) || top.contains(element)) };
    },
    prepareTyping(number) {
      const element = this.elements[number - 1];
      element.scrollIntoView({ block: "center", behavior: "instant" });
      element.focus();
      if (element.select) element.select();
    },
    choose(number, text) {
      const element = this.elements[number - 1];
      const option = [...element.options].find((option) => clean(option.text) === clean(text));
      if (!option && isPrivate(element)) return [];
      if (!option) return [...element.options].map((option) => clean(option.text)).slice(0, 50);
      element.value = option.value;
      element.dispatchEvent(new Event("input", { bubbles: true }));
      element.dispatchEvent(new Event("change", { bubbles: true }));
      return null;
    },
  };
})();
