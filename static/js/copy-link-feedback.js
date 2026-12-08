(() => {
    if (window.copyLinkFeedbackReady) return;

    const copyLinkFeedback = new WeakMap();

    function resetCopyLinkFeedback(button) {
        const feedback = copyLinkFeedback.get(button);
        clearTimeout(feedback?.timeout);
        copyLinkFeedback.delete(button);

        const label = button.querySelector("[aria-live]") ?? button.firstElementChild;
        label.textContent = "Copy Link";
        label.classList.remove("color-primary");
    }

    async function copyLinkWithFeedback(url, button) {
        resetCopyLinkFeedback(button);
        const feedback = {};
        copyLinkFeedback.set(button, feedback);

        let copied = false;
        try {
            await navigator.clipboard.writeText(url);
            copied = true;
        } catch (error) {
            console.error("Unable to copy link", error);
        }

        const dialog = button.closest("dialog");
        if (copyLinkFeedback.get(button) !== feedback || !button.isConnected || (dialog && !dialog.open)) {
            return;
        }

        const label = button.querySelector("[aria-live]") ?? button.firstElementChild;
        if (!copied) {
            label.textContent = "Copy failed. Try again";
            return;
        }

        label.textContent = "Copied!";
        label.classList.add("color-primary");
        feedback.timeout = setTimeout(() => resetCopyLinkFeedback(button), 3000);
    }

    window.copyLinkWithFeedback = copyLinkWithFeedback;
    window.resetCopyLinkFeedback = resetCopyLinkFeedback;
    window.copyLinkFeedbackReady = true;
})();
