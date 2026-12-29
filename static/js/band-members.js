(() => {
    const members = document.querySelector(".band-members");
    const inviteStatus = members.querySelector(".band-members-invite [data-band-members-status]");
    let copyReset;

    members.addEventListener("click", async (event) => {
        const options = event.target.closest("[data-band-member-options]");
        if (options) {
            const dialog = document.getElementById(options.getAttribute("aria-controls"));
            openOptionsDialog(dialog, options);
            return;
        }

        const copy = event.target.closest("[data-band-members-copy]");
        if (!copy || copy.hasAttribute("aria-busy")) return;

        const code = copy.closest(".band-members-code-box").querySelector("[data-band-members-code]");
        const label = copy.querySelector("[data-band-members-copy-label]");
        clearTimeout(copyReset);
        copy.setAttribute("aria-busy", "true");
        label.textContent = "Copy";
        inviteStatus.textContent = "";

        try {
            await navigator.clipboard.writeText(code.textContent);
            if (!copy.isConnected) return;

            label.textContent = "Copied";
            copyReset = setTimeout(() => {
                label.textContent = "Copy";
            }, 2000);
        } catch {
            if (copy.isConnected) {
                inviteStatus.textContent = "Couldn’t copy the code. Select it to copy it manually.";
            }
        } finally {
            copy.removeAttribute("aria-busy");
        }
    });

    members.addEventListener("htmx:beforeRequest", ({ detail }) => {
        if (detail.elt.matches("[data-band-members-generate]")) {
            clearTimeout(copyReset);
            const label = members.querySelector("[data-band-members-copy-label]");
            if (label) label.textContent = "Copy";
            inviteStatus.textContent = "";
        } else if (detail.elt.matches("[data-band-member-remove]")) {
            detail.elt.querySelector("[data-band-members-status]").textContent = "";
        }
    });

    members.addEventListener("htmx:afterRequest", ({ detail }) => {
        if (!detail.failed) return;

        if (detail.elt.matches("[data-band-members-generate]")) {
            inviteStatus.textContent = "Couldn’t generate an access code. Try again.";
        } else if (detail.elt.matches("[data-band-member-remove]")) {
            detail.elt.querySelector("[data-band-members-status]").textContent = "Couldn’t remove this member. Try again.";
        }
    });
})();
