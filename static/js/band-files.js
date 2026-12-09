document.querySelector("[data-files-back]")?.addEventListener("click", (event) => {
  if (window.history.length > 1) {
    event.preventDefault();
    window.history.back();
  }
});

// Copied from the song chart dialog flow, kept separate for now.
document.querySelectorAll("[data-file-dialog]").forEach((button) => {
  button.addEventListener("click", () => {
    document.getElementById(button.dataset.fileDialog)?.showModal();
  });
});

document.querySelectorAll(".band-file-dialog").forEach((dialog) => {
  dialog.querySelectorAll("[data-file-close]").forEach((button) => {
    button.addEventListener("click", () => dialog.close());
  });
  dialog.addEventListener("click", (event) => {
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
});

document.querySelectorAll("[data-file-upload]").forEach((form) => {
  const input = form.querySelector('input[type="file"]');
  const fileName = form.querySelector("[data-file-name]");
  const save = form.querySelector('button[type="submit"]');
  input.addEventListener("change", () => {
    const file = input.files?.[0];
    fileName.textContent = file?.name ?? fileName.dataset.emptyText;
    input.setCustomValidity(
      file && file.size > 20 * 1024 * 1024 ? "Choose a file smaller than or equal to 20 MB." : "",
    );
    save.disabled = !file || !input.validity.valid;
    if (file && !input.validity.valid) {
      fileName.textContent = `${file.name} — exceeds the 20 MB limit`;
    }
  });
});

document.querySelectorAll("[data-file-delete]").forEach((form) => {
  form.addEventListener("submit", (event) => {
    if (!window.confirm(`Delete this ${form.dataset.fileDelete.toLowerCase()}?`)) {
      event.preventDefault();
    }
  });
});
