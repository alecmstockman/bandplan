function getCSRFToken() {
    const tokenCookie = document.cookie
        .split("; ")
        .find((cookie) => cookie.startsWith("csrf_token="));

    return tokenCookie
        ? decodeURIComponent(tokenCookie.slice("csrf_token=".length))
        : "";
}


document.addEventListener("htmx:configRequest", (event) => {
    const unsafeMethods = ["post", "put", "patch", "delete"];

    if (!unsafeMethods.includes(event.detail.verb.toLowerCase())) {
        return;
    }

    const token = getCSRFToken();

    if (token) {
        event.detail.headers["X-CSRF-Token"] = token;
    }
});

let loginErrorTimeout;

document.addEventListener("htmx:beforeSwap", (event) => {
    const target = event.detail.target;
    const status = event.detail.xhr.status;

    const loginError = target instanceof HTMLElement && target.id === "error-message" &&
        [401, 429].includes(status);
    const verificationResendError = event.detail.pathInfo?.requestPath === "/email/verification/resend" &&
        [429, 503].includes(status);
    if (loginError || verificationResendError) {
        event.detail.shouldSwap = true;
        event.detail.isError = false;
    }
});

document.addEventListener("htmx:afterSwap", (event) => {
    const target = event.detail.target;

    if (!(target instanceof HTMLElement) || target.id !== "error-message") {
        return;
    }

    clearTimeout(loginErrorTimeout);
    if (target.querySelector("#not-verified")) {
        return;
    }

    loginErrorTimeout = setTimeout(() => {
        target.textContent = "";
    }, 5000);
});



async function copyToClipboard(text, button) {
    try {
        await navigator.clipboard.writeText(text);

        button.classList.add("copied");

        setTimeout(() => {
            button.classList.remove("copied");
        }, 1200);

    } catch (err) {
        console.error(err);
    }
}
