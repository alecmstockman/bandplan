(() => {
    const startDate = document.getElementById("event-date");
    const startTime = document.getElementById("event-start-time");
    const timezone = document.getElementById("event-timezone");
    const editSection = document.getElementById("event-edit-reminders-section");
    const reminderOptions = document.querySelectorAll("[data-reminder-minutes]");
    let reminderTimer;

    function eventStartTimestamp() {
        const localStart = `${startDate.value}T${startTime.value || "09:00"}`;
        const utcStart = Date.parse(`${localStart}Z`);
        if (!Number.isFinite(utcStart)) return NaN;

        const formatter = new Intl.DateTimeFormat("en-US", {
            timeZone: timezone.value,
            timeZoneName: "longOffset",
        });
        function offsetAt(timestamp) {
            const zoneName = formatter.formatToParts(timestamp).find(part => part.type === "timeZoneName");
            return zoneName.value.slice("GMT".length) || "Z";
        }

        // Resolve the offset at the event time, which may differ from today's offset.
        const approximateStart = Date.parse(localStart + offsetAt(utcStart));
        return Date.parse(localStart + offsetAt(approximateStart));
    }

    function updateReminderOptions() {
        clearTimeout(reminderTimer);
        const eventStart = eventStartTimestamp();
        const now = Date.now();
        let nextExpiry = Infinity;

        for (const option of reminderOptions) {
            const checkbox = option.querySelector("input");
            const remindAt = eventStart - Number(option.dataset.reminderMinutes) * 60_000;
            const requiresStartTime = option.hasAttribute("data-requires-start-time");
            const available = remindAt >= now && (!requiresStartTime || startTime.value !== "");

            option.hidden = !available;
            checkbox.disabled = !available;
            if (available) {
                nextExpiry = Math.min(nextExpiry, remindAt);
            } else if (!editSection) {
                // Keep edit selections so they can reappear if the event is moved.
                checkbox.checked = false;
            }
        }

        const hasAvailableOptions = Number.isFinite(nextExpiry);
        if (editSection) {
            editSection.hidden = !hasAvailableOptions;
        }
        if (hasAvailableOptions) {
            reminderTimer = setTimeout(updateReminderOptions, Math.min(nextExpiry - now + 1, 2_147_483_647));
        }
    }

    for (const field of [startDate, startTime, timezone]) {
        field.addEventListener("input", updateReminderOptions);
    }
    startDate.form.addEventListener("submit", updateReminderOptions);
    updateReminderOptions();
})();
