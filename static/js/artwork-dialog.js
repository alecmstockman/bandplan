document.addEventListener("click", (event) => {
  const trigger = event.target.closest("[data-artwork-dialog-trigger]");
  if (trigger) {
    document.getElementById(trigger.getAttribute("aria-controls"))?.showModal();
    return;
  }

  const closeButton = event.target.closest("[data-artwork-dialog-close]");
  if (closeButton) {
    closeButton.closest("dialog")?.close();
    return;
  }

  const dialog = event.target;
  if (!dialog.matches(".artwork-dialog[open]")) return;

  const bounds = dialog.getBoundingClientRect();
  if (
    event.clientX < bounds.left ||
    event.clientX > bounds.right ||
    event.clientY < bounds.top ||
    event.clientY > bounds.bottom
  ) {
    dialog.close();
  }
});
