(() => {
    document.addEventListener("click", (event) => {
        if (event.target.closest("[data-page-back]")) {
            if (event.metaKey || event.ctrlKey || event.shiftKey || event.altKey || window.history.length <= 1) return;
            event.preventDefault();
            window.history.back();
            return;
        }

        const copyButton = event.target.closest("#page-copy-link");
        if (copyButton) {
            copyLinkWithFeedback(window.location.href, copyButton);
            return;
        }

        const helpButton = event.target.closest("[data-page-help]");
        if (helpButton) {
            const helpDialog = document.getElementById(helpButton.getAttribute("aria-controls"));
            if (!helpDialog || helpDialog.open) return;
            helpButton.closest("dialog")?.close();
            helpDialog.showModal();
            return;
        }

        const button = event.target.closest("#open-page-options");
        if (button) {
            const dialog = document.getElementById("page-options-dialog");
            const dialogCopyButton = dialog?.querySelector("#page-copy-link");
            if (dialogCopyButton) resetCopyLinkFeedback(dialogCopyButton);
            openOptionsDialog(dialog, button);
        }
    });

    document.addEventListener("close", (event) => {
        if (event.target.id === "page-options-dialog") {
            const copyButton = event.target.querySelector("#page-copy-link");
            if (copyButton) resetCopyLinkFeedback(copyButton);
        }
    }, true);
})();
