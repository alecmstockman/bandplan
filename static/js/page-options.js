(() => {
    const button = document.getElementById("open-page-options");
    const dialog = document.getElementById("page-options-dialog");
    const copyButton = document.getElementById("page-copy-link");
    if (!button || !dialog || !copyButton) return;

    function positionDialog() {
        if (!dialog.open) return;
        const bounds = button.getBoundingClientRect();
        const margin = 8;
        const top = bounds.bottom + 6;
        dialog.style.maxWidth = `${Math.max(0, window.innerWidth - margin * 2)}px`;
        dialog.style.maxHeight = `${Math.max(0, window.innerHeight - top - margin)}px`;
        dialog.style.left = `${Math.max(margin, Math.min(bounds.right - dialog.offsetWidth, window.innerWidth - dialog.offsetWidth - margin))}px`;
        dialog.style.top = `${top}px`;
    }

    button.addEventListener("click", () => {
        resetCopyLinkFeedback(copyButton);
        dialog.showModal();
        positionDialog();
        button.setAttribute("aria-expanded", "true");
    });

    window.addEventListener("resize", positionDialog);
    window.addEventListener("scroll", positionDialog, true);

    dialog.addEventListener("close", () => {
        button.setAttribute("aria-expanded", "false");
        resetCopyLinkFeedback(copyButton);
    });

    dialog.addEventListener("click", (event) => {
        if (event.target !== dialog) return;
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

    copyButton.addEventListener("click", () => {
        copyLinkWithFeedback(window.location.href, copyButton);
    });
})();
