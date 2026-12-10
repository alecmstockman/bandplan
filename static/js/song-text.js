(() => {
  const approvedDiscards = new WeakSet();

  function dirtyEditor() {
    const editor = document.querySelector("[data-text-editor]");
    if (!editor || approvedDiscards.has(editor)) return null;
    return editor.value !== editor.defaultValue ? editor : null;
  }

  // Capture before HTMX handles links, including the Cancel and Back controls.
  document.addEventListener("click", (event) => {
    const link = event.target.closest("a[href]");
    if (!link || link.target === "_blank" || event.ctrlKey || event.metaKey ||
        event.shiftKey || event.altKey || event.button !== 0) return;

    const editor = dirtyEditor();
    if (!editor) return;
    if (!window.confirm("Discard unsaved changes?")) {
      event.preventDefault();
      event.stopImmediatePropagation();
      return;
    }
    approvedDiscards.add(editor);
  }, true);

  // A failed/cancelled navigation must not suppress subsequent warnings.
  document.addEventListener("input", (event) => {
    if (event.target === document.querySelector("[data-text-editor]")) {
      approvedDiscards.delete(event.target);
    }
  });
  document.addEventListener("htmx:afterRequest", () => {
    const editor = document.querySelector("[data-text-editor]");
    if (editor) approvedDiscards.delete(editor);
  });

  window.addEventListener("beforeunload", (event) => {
    if (!dirtyEditor()) return;
    event.preventDefault();
    event.returnValue = "";
  });
})();
