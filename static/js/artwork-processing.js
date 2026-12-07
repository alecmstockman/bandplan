// Delegated listeners also cover artwork controls replaced by HTMX previews.
(() => {
    const formSelector = "form[data-artwork-form]";
    const active = new Map();
    const requests = new WeakMap();
    const statuses = new WeakMap();
    let saveDialog;

    function pageForms(form) {
        // Profile/band image uploads and their text forms share a page.
        return form.closest(".profile-content-box")
            ? [...form.closest(".profile-content-box").querySelectorAll(formSelector)]
            : [form];
    }

    function isBusy(form) {
        return pageForms(form).some((candidate) => active.has(candidate));
    }

    function statusFor(form, source) {
        let status = statuses.get(form);
        if (!status?.isConnected) {
            status = document.createElement("div");
            status.className = "artwork-processing-status";
            const section = source.closest(".song-artwork-upload, .setlists-artwork-upload");
            if (section) {
                section.insertAdjacentElement("afterend", status);
            } else {
                // Immediate-upload forms are small image overlays; put feedback outside.
                const overview = form.closest(".profile-overview");
                if (overview) {
                    overview.insertAdjacentElement("afterend", status);
                } else {
                    form.append(status);
                }
            }
            statuses.set(form, status);
        }
        return status;
    }

    function showStatus(status, message, error = false) {
        status.replaceChildren();
        status.setAttribute("role", error ? "alert" : "status");
        status.toggleAttribute("data-error", error);
        if (!error) {
            const spinner = document.createElement("span");
            spinner.className = "spinner";
            spinner.setAttribute("aria-hidden", "true");
            status.append(spinner);
        }
        status.append(document.createTextNode(message));
    }

    function showSaveDialog() {
        if (!saveDialog?.isConnected) {
            saveDialog = document.createElement("dialog");
            saveDialog.className = "save-popup";
            saveDialog.setAttribute("aria-label", "Saving changes");
            const status = document.createElement("div");
            status.className = "saving-status";
            showStatus(status, "Saving...");
            saveDialog.append(status);
            // Escape must not suggest that an in-flight save has been canceled.
            saveDialog.addEventListener("cancel", (event) => event.preventDefault());
            document.body.append(saveDialog);
        }
        if (!saveDialog.open) saveDialog.showModal();
    }

    function begin(form, source, kind) {
        const region = source.closest(".song-artwork-upload, .setlists-artwork-upload") || form;
        const state = { form, source, kind, region, disabled: [], status: null };
        active.set(form, state);
        // Keep the live status outside the busy region so it is announced now,
        // rather than deferred until processing has already finished.
        region.setAttribute("aria-busy", "true");
        for (const candidate of pageForms(form)) {
            for (const control of candidate.elements) {
                const submit = ["submit", "image"].includes(control.type);
                const artwork = kind !== "save" && (
                    control.type === "file" || control.hasAttribute("hx-delete")
                );
                if ((submit || artwork) && !control.disabled) {
                    control.disabled = true;
                    state.disabled.push(control);
                }
            }
        }
        if (kind === "save") {
            showSaveDialog();
        } else {
            state.status = statusFor(form, source);
            showStatus(state.status, kind === "remove"
                ? "Removing artwork..." : "Uploading artwork...");
        }
        return state;
    }

    function finish(state, successful) {
        active.delete(state.form);
        state.region.removeAttribute("aria-busy");
        for (const control of state.disabled) control.disabled = false;
        if (state.kind === "save") {
            saveDialog?.close();
            return;
        }
        // Clear the file so retrying the same image fires change, and a failed
        // upload cannot accidentally be submitted with the final form.
        if (state.source.type === "file") state.source.value = "";
        if (successful) {
            state.status.remove();
        } else {
            showStatus(state.status, state.kind === "remove"
                ? "Unable to remove artwork. Please try again."
                : "Unable to upload artwork. Please choose the image again to retry.", true);
        }
    }

    async function uploadImmediately(form, source) {
        // Capture files and CSRF fields before locking upload controls.
        const body = new FormData(form);
        const state = begin(form, source, "upload");
        try {
            const response = await fetch(form.action, {
                method: "POST",
                body,
                credentials: "same-origin",
            });
            // These endpoints redirect only after successfully saving the image.
            if (!response.ok || !response.redirected) {
                finish(state, false);
                return;
            }
            window.location.assign(response.url);
        } catch {
            finish(state, false);
        }
    }

    document.addEventListener("submit", (event) => {
        const form = event.target;
        if (!form.matches(formSelector)) return;
        if (isBusy(form)) {
            event.preventDefault();
            event.stopImmediatePropagation();
            return;
        }
        if (form.hasAttribute("data-artwork-immediate")) {
            event.preventDefault();
            event.stopImmediatePropagation();
            const source = form.querySelector('input[type="file"]');
            if (source?.files.length) uploadImmediately(form, source);
        } else if (!form.hasAttribute("hx-post")) {
            // submit fires only after native constraint validation succeeds.
            begin(form, event.submitter || form, "save");
        }
    }, true);

    document.addEventListener("htmx:beforeRequest", (event) => {
        const source = event.detail.elt;
        const form = source.closest(formSelector);
        if (!form) return;
        const upload = source.getAttribute("hx-post")?.includes("/temp-art/");
        const removal = source.getAttribute("hx-delete")?.includes("/temp-art/");
        // Do not turn unrelated HTMX requests inside an artwork form into saves.
        if (!upload && !removal && source !== form) return;
        if (isBusy(form)) {
            event.preventDefault();
            return;
        }
        const state = begin(form, source, removal ? "remove" : upload ? "upload" : "save");
        requests.set(event.detail.xhr, state);
    });

    document.addEventListener("htmx:afterRequest", (event) => {
        const state = requests.get(event.detail.xhr);
        if (!state) return;
        requests.delete(event.detail.xhr);
        finish(state, event.detail.successful === true);
    });

    // Native navigation may restore this exact DOM from the back/forward cache.
    window.addEventListener("pageshow", () => {
        for (const state of active.values()) finish(state, true);
        saveDialog?.close();
    });
})();
