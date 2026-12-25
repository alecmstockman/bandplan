(() => {
    const tabList = document.querySelector(".event-form-tabs");
    const form = tabList.closest("form");
    const tabs = [...tabList.querySelectorAll('[role="tab"]')];
    const panels = new Map(tabs.map((tab) => [
        tab,
        document.getElementById(tab.getAttribute("aria-controls")),
    ]));
    const infoTab = document.getElementById("event-info-tab");
    const scheduleTab = document.getElementById("event-schedule-tab");
    const tickets = document.getElementById("event-create-tickets-section");
    const eventType = document.getElementById("event-type-entry");
    const typesWithoutSchedule = ["photos", "writing", "recording", "meeting", "press", "unavailable"];
    const optionalFields = [
        ...tickets.querySelectorAll("input"),
        ...panels.get(scheduleTab).querySelectorAll("input, textarea"),
    ];
    let selectedTab = infoTab;

    function selectTab(nextTab) {
        selectedTab = nextTab;
        for (const [tab, panel] of panels) {
            const selected = tab === nextTab;
            tab.setAttribute("aria-selected", selected);
            tab.tabIndex = selected ? 0 : -1;
            panel.hidden = !selected;
        }
    }

    function updateTypeVisibility() {
        const hideSchedule = typesWithoutSchedule.includes(eventType.value);
        scheduleTab.hidden = hideSchedule;
        tickets.hidden = hideSchedule;
        // Keep values in the form without validating fields unavailable for this event type.
        for (const field of optionalFields) {
            field.readOnly = hideSchedule;
        }
        if (hideSchedule && selectedTab === scheduleTab) {
            selectTab(infoTab);
        }
    }

    for (const tab of tabs) {
        tab.addEventListener("click", () => selectTab(tab));
    }

    tabList.addEventListener("keydown", (event) => {
        const visibleTabs = tabs.filter((tab) => !tab.hidden);
        const index = visibleTabs.indexOf(event.target);
        if (index === -1) return;

        let nextIndex;
        switch (event.key) {
            case "ArrowLeft":
                nextIndex = (index + visibleTabs.length - 1) % visibleTabs.length;
                break;
            case "ArrowRight":
                nextIndex = (index + 1) % visibleTabs.length;
                break;
            case "Home":
                nextIndex = 0;
                break;
            case "End":
                nextIndex = visibleTabs.length - 1;
                break;
            default:
                return;
        }

        event.preventDefault();
        const nextTab = visibleTabs[nextIndex];
        selectTab(nextTab);
        nextTab.focus();
    });

    form.addEventListener("invalid", (event) => {
        const firstInvalid = form.querySelector("input:invalid, select:invalid, textarea:invalid");
        if (event.target !== firstInvalid) return;

        const panel = firstInvalid.closest(".event-form-panel");
        if (panel?.hidden) {
            selectTab(document.getElementById(panel.getAttribute("aria-labelledby")));
        }
    }, true);

    eventType.addEventListener("change", updateTypeVisibility);
    updateTypeVisibility();
})();
