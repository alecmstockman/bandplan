(() => {
    let activeDialog;
    let activeTrigger;
    let blurOnBackdropClick;

    function positionOptionsDialog() {
        if (!activeDialog?.open) return;

        const viewport = window.visualViewport;
        const padding = 8;
        const gap = 6;
        const left = (viewport?.offsetLeft ?? 0) + padding;
        const top = (viewport?.offsetTop ?? 0) + padding;
        const right = left + (viewport?.width ?? window.innerWidth) - padding * 2;
        const bottom = top + (viewport?.height ?? window.innerHeight) - padding * 2;
        const anchor = activeTrigger.getBoundingClientRect();
        const below = bottom - anchor.bottom - gap;
        const above = anchor.top - gap - top;

        activeDialog.style.maxWidth = `${right - left}px`;
        activeDialog.style.maxHeight = `${Math.max(0, Math.min(bottom - top, Math.max(above, below)))}px`;

        const { width, height } = activeDialog.getBoundingClientRect();
        const preferredTop = height <= below || below >= above
            ? anchor.bottom + gap
            : anchor.top - gap - height;

        activeDialog.style.left = `${Math.max(left, Math.min(anchor.right, right) - width)}px`;
        activeDialog.style.top = `${Math.max(top, Math.min(preferredTop, bottom - height))}px`;
    }

    window.openOptionsDialog = (dialog, trigger, { blurOnBackdrop = false } = {}) => {
        if (!dialog || dialog.open) return;

        if (activeDialog === dialog) activeTrigger.setAttribute("aria-expanded", "false");
        trigger.focus({ preventScroll: true });
        dialog.tabIndex = -1;
        dialog.autofocus = true;
        dialog.showModal();
        dialog.focus({ preventScroll: true });
        trigger.setAttribute("aria-haspopup", "dialog");
        if (dialog.id) trigger.setAttribute("aria-controls", dialog.id);
        trigger.setAttribute("aria-expanded", "true");
        activeDialog = dialog;
        activeTrigger = trigger;
        blurOnBackdropClick = blurOnBackdrop;
        positionOptionsDialog();

        dialog.addEventListener("close", () => {
            if (dialog.open) return;
            trigger.setAttribute("aria-expanded", "false");
            if (activeDialog === dialog) {
                activeDialog = null;
                activeTrigger = null;
            }
        }, { once: true });
    };

    document.addEventListener("click", (event) => {
        if (event.target !== activeDialog || !activeDialog?.open) return;

        const { left, right, top, bottom } = activeDialog.getBoundingClientRect();
        if (event.clientX < left || event.clientX > right ||
            event.clientY < top || event.clientY > bottom) {
            const trigger = blurOnBackdropClick && event.detail > 0 ? activeTrigger : null;
            activeDialog.close();
            if (trigger && trigger === document.activeElement) trigger.blur();
        }
    });

    document.addEventListener("htmx:beforeCleanupElement", (event) => {
        if (activeDialog?.open &&
            (event.target.contains(activeTrigger) || event.target.contains(activeDialog))) {
            activeDialog.close();
        }
    });

    window.addEventListener("resize", positionOptionsDialog);
    window.addEventListener("scroll", positionOptionsDialog, true);
    window.visualViewport?.addEventListener("resize", positionOptionsDialog);
    window.visualViewport?.addEventListener("scroll", positionOptionsDialog);
})();
