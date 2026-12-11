(() => {
    const form = document.getElementById("event-edit-form");
    const dialog = document.getElementById("event-recurrence-dialog");
    if (!form || !dialog) return;

    const dialogForm = document.getElementById("event-recurrence-dialog-form");
    const recurrence = document.getElementById("event-recurrence");
    const count = document.getElementById("event-recurrence-count");
    const scope = document.getElementById("event-recurrence-update");
    const explanation = document.getElementById("event-recurrence-explanation");
    const save = document.getElementById("event-recurrence-save");
    const choices = [...dialogForm.querySelectorAll('input[name="scope"]')];
    const initialRecurrence = recurrence.value;
    const initialCount = count.value;
    let confirmed = false;
    let submitter;

    function snapshot() {
        return JSON.stringify([...new FormData(form)].filter(([name]) =>
            name !== "event-recurrence-update" && name !== "gorilla.csrf.Token"
        ).map(([name, value]) => [
            name,
            value instanceof File
                ? (value.name ? [value.name, value.size, value.lastModified] : null)
                : value
        ]));
    }

    const initialValues = snapshot();

    // Intercept before the document-level artwork handler starts its saving UI.
    window.addEventListener("submit", (event) => {
        if (event.target !== form || confirmed) return;
        event.preventDefault();
        event.stopImmediatePropagation();
        if (form.querySelector('[aria-busy="true"]') || form.getAttribute("aria-busy") === "true") return;
        if (snapshot() === initialValues || !form.reportValidity()) return;

        submitter = event.submitter;
        const repeatChanged = recurrence.value !== initialRecurrence ||
            (recurrence.value !== "none" && count.value !== initialCount);
        choices[0].disabled = repeatChanged;
        explanation.hidden = !repeatChanged;
        choices.forEach((choice) => {
            choice.checked = !repeatChanged && choice.value === "this";
        });
        save.disabled = repeatChanged;
        dialog.showModal();
    }, true);

    dialogForm.addEventListener("change", () => {
        save.disabled = !choices.some((choice) => choice.checked && !choice.disabled);
    });

    dialogForm.addEventListener("submit", (event) => {
        event.preventDefault();
        const selected = choices.find((choice) => choice.checked && !choice.disabled);
        if (!selected || !form.reportValidity()) return;
        scope.value = selected.value;
        dialog.close();
        confirmed = true;
        try {
            form.requestSubmit(submitter || undefined);
        } finally {
            confirmed = false;
        }
    });

    document.getElementById("event-recurrence-cancel").addEventListener("click", () => dialog.close());

    // Check both ends of the gesture so dragging out of the dialog won't dismiss it.
    function outside(event) {
        const bounds = dialog.getBoundingClientRect();
        return event.clientX < bounds.left || event.clientX > bounds.right ||
            event.clientY < bounds.top || event.clientY > bounds.bottom;
    }
    let startedOutside = false;
    dialog.addEventListener("pointerdown", (event) => {
        startedOutside = event.target === dialog && outside(event);
    });
    dialog.addEventListener("click", (event) => {
        if (startedOutside && event.target === dialog && outside(event)) dialog.close();
        startedOutside = false;
    });
})();
