const assert = require("node:assert/strict");
const { readFileSync } = require("node:fs");
const { join } = require("node:path");
const { test } = require("node:test");
const { runInNewContext } = require("node:vm");

const source = readFileSync(join(__dirname, "../static/js/song-text.js"), "utf8");

function setup() {
  const listeners = {};
  const editor = { id: "song-text-value", value: "original", defaultValue: "original" };
  const state = { editor, confirm: false, prompts: 0 };
  const listen = (name, handler) => { listeners[name] = handler; };
  runInNewContext(source, {
    document: {
      querySelector: (selector) => {
        assert.equal(selector, "[data-text-editor]");
        return state.editor;
      },
      addEventListener: listen,
    },
    window: {
      addEventListener: listen,
      confirm: (message) => {
        assert.equal(message, "Discard unsaved changes?");
        state.prompts++;
        return state.confirm;
      },
    },
  });
  state.fire = (name, extra = {}) => {
    const event = {
      button: 0,
      target: { closest: () => ({ target: "" }) },
      prevented: false,
      stopped: false,
      preventDefault() { this.prevented = true; },
      stopImmediatePropagation() { this.stopped = true; },
      ...extra,
    };
    listeners[name](event);
    return event;
  };
  return state;
}

test("unchanged text navigates without a warning", () => {
  const state = setup();
  assert.equal(state.fire("click").prevented, false);
  assert.equal(state.prompts, 0);
  assert.equal(state.fire("beforeunload").prevented, false);
});

test("rejecting discard blocks both navigation and HTMX", () => {
  const state = setup();
  state.editor.value = "changed";
  const event = state.fire("click");
  assert.equal(state.prompts, 1);
  assert.equal(event.prevented, true);
  assert.equal(event.stopped, true);
  assert.equal(state.fire("beforeunload").prevented, true);
});

test("confirming discard allows navigation without a second unload warning", () => {
  const state = setup();
  state.editor.value = "changed";
  state.confirm = true;
  assert.equal(state.fire("click").prevented, false);
  assert.equal(state.fire("beforeunload").prevented, false);
});

test("failed HTMX navigation restores the unsaved changes warning", () => {
  const state = setup();
  state.editor.value = "changed";
  state.confirm = true;
  state.fire("click");
  state.fire("htmx:afterRequest");
  assert.equal(state.fire("beforeunload").prevented, true);
});

test("editing after a confirmed discard restores the warning", () => {
  const state = setup();
  state.editor.value = "changed";
  state.confirm = true;
  state.fire("click");
  state.fire("input", { target: state.editor });
  assert.equal(state.fire("beforeunload").prevented, true);
});

test("saving or cancelling removes the editor and its unload warning", () => {
  const state = setup();
  state.editor.value = "changed";
  state.editor = null;
  assert.equal(state.fire("beforeunload").prevented, false);
});

test("new-tab navigation leaves the unsaved editor alone", () => {
  const state = setup();
  state.editor.value = "changed";
  state.fire("click", { metaKey: true });
  assert.equal(state.prompts, 0);
  assert.equal(state.fire("beforeunload").prevented, true);
});

test("reverting edits does not trigger a warning", () => {
  const state = setup();
  state.editor.value = "changed";
  state.editor.value = state.editor.defaultValue;
  assert.equal(state.fire("beforeunload").prevented, false);
});

test("event notes use the same discard guard as song text", () => {
  const state = setup();
  state.editor.id = "event-notes-value";
  state.editor.value = "unsaved event notes";
  assert.equal(state.fire("click").prevented, true);
  state.confirm = true;
  state.fire("click");
  state.fire("input", { target: state.editor });
  assert.equal(state.fire("beforeunload").prevented, true);
});
