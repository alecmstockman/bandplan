(() => {
    const button = document.getElementById("open-page-options");
    const dialog = document.getElementById("page-options-dialog");
    const copyButton = document.getElementById("page-copy-link");
    if (!button || !dialog || !copyButton) return;

    button.addEventListener("click", () => {
        resetCopyLinkFeedback(copyButton);
        openOptionsDialog(dialog, button);
    });

    dialog.addEventListener("close", () => {
        resetCopyLinkFeedback(copyButton);
    });

    copyButton.addEventListener("click", () => {
        copyLinkWithFeedback(window.location.href, copyButton);
    });
})();
