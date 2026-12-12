(() => {
    const form = document.getElementById("calendar-subscription-form");
    if (!form) return;
    const filters = document.getElementById("calendar-subscription-filters");
    const generateButton = document.getElementById("generate-calendar-subscription");
    const errorMessage = document.getElementById("calendar-subscription-error");
    const result = document.getElementById("calendar-subscription-result");
    const urlInput = document.getElementById("calendar-subscription-url");
    const copyButton = document.getElementById("copy-calendar-subscription");
    let generating = false;

    form.addEventListener("submit", async (event) => {
        event.preventDefault();
        if (generating || urlInput.value) return;

        const options = {};
        filters.querySelectorAll('input[type="checkbox"]').forEach((input) => {
            options[input.name] = input.checked;
        });
        if (!Object.values(options).some(Boolean)) {
            errorMessage.textContent = "Choose at least one category to include.";
            errorMessage.hidden = false;
            return;
        }

        generating = true;
        errorMessage.hidden = true;
        generateButton.disabled = true;
        filters.disabled = true;
        generateButton.textContent = "Generating…";
        form.setAttribute("aria-busy", "true");

        try {
            const response = await fetch("/api/calendar/feeds", {
                method: "POST",
                credentials: "same-origin",
                headers: {
                    "Content-Type": "application/json",
                    "Accept": "application/json",
                    "X-CSRF-Token": form.elements.namedItem("gorilla.csrf.Token").value,
                },
                body: JSON.stringify(options),
            });
            if (!response.ok || !response.headers.get("Content-Type")?.includes("application/json")) {
                throw new Error("Unable to generate a subscription link. Please try again.");
            }
            const data = await response.json();
            const url = new URL(data.url);
            if (!["http:", "https:"].includes(url.protocol)) {
                throw new Error("The server returned an invalid subscription link.");
            }
            urlInput.value = url.href;
            result.hidden = false;
            generateButton.hidden = true;
            urlInput.focus();
        } catch (error) {
            errorMessage.textContent = "Unable to generate a subscription link. Please try again.";
            errorMessage.hidden = false;
            filters.disabled = false;
            generateButton.disabled = false;
        } finally {
            generating = false;
            generateButton.textContent = "Generate subscription link";
            form.removeAttribute("aria-busy");
        }
    });

    urlInput.addEventListener("click", () => urlInput.select());
    copyButton.addEventListener("click", () => copyLinkWithFeedback(urlInput.value, copyButton));
})();
