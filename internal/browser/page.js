// Runs in a world of its own: the page cannot see or change what is here.
(() => {
  // A field of a form takes the place of the property of the form that has its name, such as "closest".
  const real = (node, name) => {
    const value = Reflect.get(Object.getPrototypeOf(node), name, node);
    return typeof value === "function" ? value.bind(node) : value;
  };
  const matches = (element, selector) => real(element, "matches")(selector);
  const clean = (text) => (text || "").replace(/\s+/g, " ").trim();
  // A link inside an SVG picture keeps its address as the page wrote it, in an object.
  const addressOf = (link) => {
    const address = real(link, "href");
    if (typeof address === "string") return address;
    return URL.canParse(address.baseVal, document.baseURI) ? new URL(address.baseVal, document.baseURI).href : address.baseVal;
  };
  const isVisible = (element) => {
    const box = real(element, "getBoundingClientRect")();
    return box.width > 0 && box.height > 0 && getComputedStyle(element).visibility !== "hidden";
  };
  // What is inside these areas can be something the person typed, so it never leaves the page.
  const EDITABLE = '[contenteditable=""],[contenteditable=true i],[contenteditable=plaintext-only i]';
  // Code editors draw the text apart from the field that receives it. A sample that nobody can change is read.
  const CODE_EDITOR = ".monaco-editor,:is(.CodeMirror,.ace_editor):has(textarea:not([readonly],:disabled))";
  const AREA = `${EDITABLE},[role~=textbox i],[role~=searchbox i],${CODE_EDITOR}`;
  const takesText = (element) => getComputedStyle(element).webkitUserModify !== "read-only"; // A style is enough to make it editable.
  // The page draws these only when the user gets near them, and until then innerText leaves them out.
  const isWaiting = (element) => real(element, "checkVisibility")() && !real(element, "checkVisibility")({ contentVisibilityAuto: true }) || getComputedStyle(element).contentVisibility === "auto";
  const isAllEditable = () => document.designMode === "on" || takesText(document.documentElement);
  let areas = new Set(), walked = new Set(); // The text of the walked ones is put together here, one part at a time.
  const findAreas = () => {
    const all = [...document.querySelectorAll("*")];
    areas = new Set(all.filter((element) => {
      if (matches(element, AREA) || real(element, "editContext")) return true;
      const parent = real(element, "parentElement");
      return parent && takesText(element) && !takesText(parent);
    }));
    walked = new Set();
    for (const area of [...areas, ...all.filter(isWaiting)]) for (let around = real(area, "parentElement"); around && !walked.has(around); around = real(around, "parentElement")) walked.add(around);
  };
  const isPrivate = (element) => {
    if (isAllEditable()) return true;
    for (; element; element = real(element, "parentElement")) if (areas.has(element)) return true;
    return false;
  };
  const isShown = (text) => {
    const parent = real(text, "parentElement"), { display, visibility } = getComputedStyle(parent);
    const range = document.createRange();
    range.selectNodeContents(text);
    return range.getClientRects().length > 0 && visibility === "visible" && (display === "contents" || real(parent, "checkVisibility")());
  };
  // Goes around the areas instead of hiding them: the styles of the page could show them again.
  const textOf = (element, isInWaiting = isWaiting(element)) => {
    if (isPrivate(element) || getComputedStyle(element).contentVisibility === "hidden") return "";
    if ("innerText" in element && !isInWaiting && !walked.has(element)) return real(element, "innerText");
    const nodes = [...real(element, "childNodes")];
    const summary = matches(element, "details:not([open])") && nodes.find((node) => real(node, "nodeType") === Node.ELEMENT_NODE && matches(node, "summary"));
    const keepsSpaces = getComputedStyle(element).whiteSpace.startsWith("pre");
    let text = "";
    for (const child of summary === false ? nodes : nodes.filter((node) => node === summary)) {
      const type = real(child, "nodeType");
      if (type === Node.TEXT_NODE && isShown(child)) text += keepsSpaces ? child.data : child.data.replace(/\s+/g, " ");
      if (type !== Node.ELEMENT_NODE) continue;
      const { display } = getComputedStyle(child);
      if (display === "none" || display === "" || (display !== "contents" && !real(child, "checkVisibility")())) continue;
      const edge = display === "table-cell" ? "\t" : /^(inline|contents|ruby)/.test(display) ? "" : "\n";
      text += matches(child, "br") ? "\n" : edge + textOf(child, isInWaiting || isWaiting(child)) + edge;
    }
    return text;
  };
  const describe = (element) => {
    if (isPrivate(real(element, "parentElement"))) return ""; // The name of the area itself comes from the page.
    const label = real(element, "getAttribute")("aria-label") || (element.labels && element.labels[0] && textOf(element.labels[0]));
    const text = matches(element, "input[type=submit],input[type=button]") ? element.value : matches(element, "input,select,textarea") ? "" : textOf(element) || (matches(element, "svg *") && real(element, "querySelector")(":scope > title")?.textContent);
    return clean(label || text || real(element, "placeholder") || real(element, "title") || real(element, "name")).slice(0, 120);
  };
  const kindOf = (element) => {
    if (element === document.body && isAllEditable()) return "field";
    if (matches(element, "a")) return "link";
    if (matches(element, "select")) return "choice";
    if (matches(element, "input[type=password]")) return "password field";
    if (matches(element, "input[type=checkbox],input[type=radio]")) return "checkbox";
    if (matches(element, `input:not([type=submit]):not([type=button]):not([type=image]),textarea`) || areas.has(element)) return "field";
    return "button";
  };
  // Only tells whether there is something: it can be private, such as a code or a card number.
  const stateOf = (element) => {
    const kind = kindOf(element);
    if (kind === "checkbox") return element.checked ? " (checked)" : " (not checked)";
    if (kind !== "field" && kind !== "password field") return "";
    const written = matches(element, CODE_EDITOR) && real(element, "querySelector")(".view-lines,.CodeMirror-line,.ace_text-layer") || element; // Without the line numbers.
    const isDrawn = real(written, "checkVisibility")({ contentVisibilityAuto: true }); // Otherwise innerText is empty.
    const text = matches(element, "input,textarea") ? element.value : (real(element, "editContext")?.text || ((isDrawn ? real(written, "innerText") : null) ?? real(written, "textContent"))).replace(/\u200b/g, "").trim();
    return text ? " (filled)" : " (empty)";
  };
  globalThis.cubetrail = {
    elements: [],
    read() {
      findAreas();
      const controls = `a[*|href],button,input:not([type=hidden]),select,textarea,[role=button]${isAllEditable() ? ",body" : ""}`;
      this.elements = [...document.querySelectorAll("*")].filter((element) => matches(element, controls) || areas.has(element)).filter(isVisible).slice(0, 200);
      const lines = this.elements.map((element, index) => `[${index + 1}] ${kindOf(element)}: ${describe(element) || "no name"}${stateOf(element)}${matches(element, "a") && !isPrivate(element) ? ` (${addressOf(element).slice(0, 300)})` : ""}`);
      return { title: document.title, url: location.href, text: (document.body ? textOf(document.body) : "").replace(/\n{3,}/g, "\n\n"), elements: lines };
    },
    find(number) {
      const element = this.elements[number - 1];
      if (!element || !real(element, "isConnected")) return null;
      findAreas();
      return { kind: kindOf(element), name: describe(element), host: location.hostname };
    },
    target(number) {
      const element = this.elements[number - 1];
      real(element, "scrollIntoView")({ block: "center", behavior: "instant" });
      const box = real(element, "getBoundingClientRect")();
      const x = box.x + box.width / 2, y = box.y + box.height / 2;
      const top = document.elementFromPoint(x, y);
      return { x, y, covered: !top || !(real(element, "contains")(top) || real(top, "contains")(element)) };
    },
    prepareTyping(number) {
      const element = this.elements[number - 1];
      real(element, "scrollIntoView")({ block: "center", behavior: "instant" });
      const hasFocus = () => real(element, "contains")(real(document, "activeElement"));
      real(element, "focus")();
      if (!hasFocus()) real(element, "querySelector")("textarea,input")?.focus();
      if (matches(element, "input,textarea")) element.select();
      return hasFocus(); // Otherwise the text would go to another field.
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
