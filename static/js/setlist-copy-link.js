const setlistCopyLinkFeedback = new WeakMap();

function resetSetlistCopyLinkFeedback(button) {
    const feedback = setlistCopyLinkFeedback.get(button);
    clearTimeout(feedback?.timeout);
    setlistCopyLinkFeedback.delete(button);

    const label = button.firstElementChild;
    label.textContent = "Copy Link";
    label.classList.remove("color-primary");
}

async function copySetlistLinkWithFeedback(url, button) {
    resetSetlistCopyLinkFeedback(button);
    const feedback = {};
    setlistCopyLinkFeedback.set(button, feedback);

    let copied = false;
    try {
        await navigator.clipboard.writeText(url);
        copied = true;
    } catch (error) {
        console.error("Unable to copy setlist link", error);
    }

    if (setlistCopyLinkFeedback.get(button) !== feedback || !button.isConnected || !button.closest("dialog")?.open) {
        return;
    }

    const label = button.firstElementChild;
    if (!copied) {
        label.textContent = "Copy failed. Try again";
        return;
    }

    label.textContent = "Copied!";
    label.classList.add("color-primary");
    feedback.timeout = setTimeout(() => resetSetlistCopyLinkFeedback(button), 3000);
}
