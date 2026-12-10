const notificationSettings = document.getElementById("notification-settings");
const notificationSettingsStatus = document.getElementById("notification-settings-status");

notificationSettings?.addEventListener("change", async (event) => {
    const toggle = event.target;
    if (!toggle.matches('input[type="checkbox"][data-channel]')) {
        return;
    }

    const enabled = toggle.checked;
    // Serialize saves on this page so feedback describes the latest action.
    const toggles = notificationSettings.querySelectorAll("input[data-channel]");
    toggles.forEach(input => { input.disabled = true; });
    notificationSettingsStatus.textContent = "Saving…";
    try {
        const response = await fetch("/settings/notifications", {
            method: "POST",
            headers: {
                "Content-Type": "application/x-www-form-urlencoded",
                "X-CSRF-Token": notificationSettings.dataset.csrfToken,
            },
            body: new URLSearchParams({
                channel: toggle.dataset.channel,
                enabled: String(enabled),
            }),
        });
        if (response.status !== 204) {
            throw new Error("Could not save notification setting");
        }
        notificationSettingsStatus.textContent = "Saved.";
    } catch {
        toggle.checked = !enabled;
        notificationSettingsStatus.textContent = "Could not save. Your change was reverted. Please try again.";
    } finally {
        toggles.forEach(input => { input.disabled = false; });
    }
});
