import assert from "node:assert/strict";
import fs from "node:fs";
import vm from "node:vm";

const source = fs.readFileSync(new URL("../js/ui.js", import.meta.url), "utf8");

function renderNavigation() {
  const listeners = {};
  const elements = new Map();
  const makeElement = (id) => ({
    id,
    open: false,
    attributes: {},
    addEventListener(type, callback) { listeners[id + ":" + type] = callback; },
    setAttribute(name, value) { this.attributes[name] = value; },
    focus() { this.focused = true; },
    showModal() { this.open = true; },
    close() {
      this.open = false;
      listeners[id + ":close"]?.();
    },
    contains() { return true; },
    querySelector() { return { contains: () => true }; },
    querySelectorAll() { return []; },
    classList: { add() {}, remove() {} },
  });
  const nav = { innerHTML: "", className: "", querySelectorAll: () => [] };
  const document = {
    getElementById(id) {
      if (id === "nav") return nav;
      if (!elements.has(id)) {
        elements.set(id, makeElement(id));
      }
      return elements.get(id);
    },
    addEventListener(type, callback) { listeners["document:" + type] = callback; },
  };
  const context = {
    document,
    auth: { getUser: () => ({ nama: "Nadia", role: "admin" }), logout() {} },
    setTimeout,
  };
  context.window = context;
  vm.runInNewContext(source, context);
  context.ui.renderNav("dashboard");
  return { nav, listeners, elements };
}

const { nav, listeners, elements } = renderNavigation();
assert.match(nav.innerHTML, /<dialog[^>]*id="navDrawer"/);
assert.match(nav.innerHTML, /aria-expanded="false"/);
assert.match(nav.innerHTML, /aria-current="page"/);
assert.match(nav.innerHTML, /navLogout/);

listeners["navToggle:click"]();
assert.equal(elements.get("navDrawer").open, true);
assert.equal(elements.get("navToggle").attributes["aria-expanded"], "true");
assert.equal(elements.get("navClose").focused, true);

listeners["navClose:click"]();
assert.equal(elements.get("navDrawer").open, false);
assert.equal(elements.get("navToggle").attributes["aria-expanded"], "false");
assert.equal(elements.get("navToggle").focused, true);
