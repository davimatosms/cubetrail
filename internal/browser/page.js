// Runs in a world of its own: the page cannot see or change what is here.
(() => {
  const clean = (text) => (text || "").replace(/\s+/g, " ").trim();
  const isVisible = (element) => {
    const box = element.getBoundingClientRect();
    return box.width > 0 && box.height > 0 && getComputedStyle(element).visibility !== "hidden";
  };
  const describe = (element) => {
    const label = element.getAttribute("aria-label") || (element.labels && element.labels[0] && element.labels[0].innerText);
    const text = element.matches("input[type=submit],input[type=button]") ? element.value : element.matches("input,select,textarea") ? "" : element.innerText;
    return clean(label || text || element.placeholder || element.title || element.name).slice(0, 120);
  };
  const kindOf = (element) => {
    if (element.matches("a")) return "link";
    if (element.matches("select")) return "choice";
    if (element.matches("input[type=password]")) return "password field";
    if (element.matches("input[type=checkbox],input[type=radio]")) return "checkbox";
    if (element.matches("input:not([type=submit]):not([type=button]):not([type=image]),textarea,[contenteditable=true]")) return "field";
    return "button";
  };
  // Only tells whether there is something: it can be private, such as a code or a card number.
  const stateOf = (element) => {
    const kind = kindOf(element);
    if (kind === "checkbox") return element.checked ? " (checked)" : " (not checked)";
    if (kind !== "field" && kind !== "password field") return "";
    return (element.isContentEditable ? element.innerText.trim() : element.value) ? " (filled)" : " (empty)";
  };
  globalThis.cubetrail = {
    elements: [],
    read() {
      this.elements = [...document.querySelectorAll("a[href],button,input:not([type=hidden]),select,textarea,[role=button],[contenteditable=true]")].filter(isVisible).slice(0, 200);
      const lines = this.elements.map((element, index) => `[${index + 1}] ${kindOf(element)}: ${describe(element) || "no name"}${stateOf(element)}${element.matches("a") ? ` (${element.href.slice(0, 300)})` : ""}`);
      return { title: document.title, url: location.href, text: (document.body ? document.body.innerText : "").replace(/\n{3,}/g, "\n\n"), elements: lines };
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
      if (!option) return [...element.options].map((option) => clean(option.text)).slice(0, 50);
      element.value = option.value;
      element.dispatchEvent(new Event("input", { bubbles: true }));
      element.dispatchEvent(new Event("change", { bubbles: true }));
      return null;
    },
  };
})();
