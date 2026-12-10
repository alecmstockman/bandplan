
let notificationReconnectAttempts = 0;
let notificationReconnectTimer = null;
let notificationPageActive = true;
const reportedPushEndpoints = new WeakMap();

// Opt in from this app's console; never log raw push endpoints or keys.
async function logPushPresence(event, details = {}, endpoint = null) {
    try {
        if (localStorage.getItem("bandplan.pushPresenceDiagnostics") !== "true") {
            return;
        }
        let endpointID = "";
        if (endpoint) {
            const digest = await crypto.subtle.digest(
                "SHA-256", new TextEncoder().encode(endpoint),
            );
            endpointID = Array.from(new Uint8Array(digest).slice(0, 8))
                .map(byte => byte.toString(16).padStart(2, "0")).join("");
        }
        console.info("[BandPlan push presence]", {
            timestamp: new Date().toISOString(),
            event,
            visibility: document.visibilityState,
            socketState: window.notificationSocket?.readyState ?? null,
            ...details,
            endpoint_id: endpointID,
        });
    } catch {
        // Diagnostics must never affect notification delivery or presence.
    }
}

async function getExistingPushEndpoint() {
    if (!("serviceWorker" in navigator) || !("PushManager" in window)) {
        void logPushPresence("subscription_unavailable", { reason: "unsupported" });
        return null;
    }

    void logPushPresence("service_worker_wait_started");
    const registration = await navigator.serviceWorker.ready;
    void logPushPresence("service_worker_ready");
    const subscription = await registration.pushManager.getSubscription();

    return subscription?.endpoint ?? null;
}

function sendPushPresence(socket, endpoint, visible) {
    if (socket?.readyState !== WebSocket.OPEN) {
        void logPushPresence("report_not_sent", { reason: "socket_not_open", visible }, endpoint);
        return;
    }

    socket.send(JSON.stringify({ type: "push_presence", endpoint, visible }));
    void logPushPresence("report_sent", { visible }, endpoint);
    if (visible) {
        reportedPushEndpoints.set(socket, endpoint);
    } else {
        reportedPushEndpoints.delete(socket);
    }
}

function clearPushPresence(socket) {
    const endpoint = reportedPushEndpoints.get(socket);
    if (endpoint) {
        sendPushPresence(socket, endpoint, false);
    }
}

async function reportPushPresence(socket) {
    if (
        !notificationPageActive ||
        document.visibilityState !== "visible" ||
        socket?.readyState !== WebSocket.OPEN
    ) {
        void logPushPresence("report_skipped", { pageActive: notificationPageActive });
        return;
    }

    try {
        const endpoint = await getExistingPushEndpoint();
        void logPushPresence("subscription_lookup", { found: Boolean(endpoint) }, endpoint);

        if (!notificationPageActive || document.visibilityState !== "visible") {
            return;
        }

        if (endpoint) {
            sendPushPresence(socket, endpoint, true);
        } else {
            clearPushPresence(socket);
        }
    } catch (error) {
        void logPushPresence("report_failed", { errorName: error?.name ?? "Error" });
        console.error("Unable to report push presence: ", error);
    }
}

function displayNotification(notificationElement) {
    let icon = document.getElementById("notification-icon");

    if (!icon) {
        icon = document.createElement("div");
        icon.id = "notification-icon";
        icon.textContent = "0";
        notificationElement.prepend(icon);
    }

    const currentCount = Number.parseInt(icon.textContent, 10) || 0;
    icon.textContent = String(currentCount + 1);
}

function handleIncomingNotification(event) {
    let notification;

    try {
        notification = JSON.parse(event.data);
    } catch (error) {
        console.error("Unable to parse WebSocket notification:", error);
        return;
    }

    if (notification.type !== "notification_message") {
        return;
    }

    const notificationElement = document.getElementById("notification-box");
    if (notificationElement) {
        displayNotification(notificationElement);
    }
}

function scheduleNotificationReconnect() {
    if (notificationReconnectTimer) {
        return;
    }

    const delay = Math.min(
        1000 * Math.pow(2, notificationReconnectAttempts),
        30000,
    );
    notificationReconnectAttempts++;

    notificationReconnectTimer = window.setTimeout(() => {
        notificationReconnectTimer = null;
        window.notificationSocket = connectNotificationWebSocket();
    }, delay);
}

function connectNotificationWebSocket() {
    const protocol = window.location.protocol === "https:" ? "wss:" : "ws:";
    const socketURL = `${protocol}//${window.location.host}/ws/notifications`;
    const socket = new WebSocket(socketURL);

    socket.addEventListener("open", async () => {
        void logPushPresence("socket_open");
        notificationReconnectAttempts = 0;

        if (notificationReconnectTimer) {
            window.clearTimeout(notificationReconnectTimer);
            notificationReconnectTimer = null;
        }

        await reportPushPresence(socket);
    });

    socket.addEventListener("message", handleIncomingNotification);

    socket.addEventListener("close", (event) => {
        void logPushPresence("socket_closed", { code: event.code, clean: event.wasClean });
        if (notificationPageActive && window.notificationSocket === socket) {
            scheduleNotificationReconnect();
        }
    });

    socket.addEventListener("error", (error) => {
        void logPushPresence("socket_error");
        console.error("Notification WebSocket error:", error);
    });

    return socket;
}

if (document.getElementById("notification-box")) {
    window.notificationSocket = connectNotificationWebSocket();
}

window.addEventListener("pagehide", () => {
    void logPushPresence("pagehide");
    notificationPageActive = false;

    if (notificationReconnectTimer) {
        window.clearTimeout(notificationReconnectTimer);
        notificationReconnectTimer = null;
    }

    const socket = window.notificationSocket;
    clearPushPresence(socket);
    socket?.close(1000, "Page hidden");
});

window.addEventListener("pageshow", (event) => {
    void logPushPresence("pageshow", { persisted: event.persisted });
    notificationPageActive = true;

    if (event.persisted && document.getElementById("notification-box")) {
        window.notificationSocket = connectNotificationWebSocket();
    }
});

document.addEventListener("visibilitychange", () => {
    void logPushPresence("visibilitychange");
    const socket = window.notificationSocket;
    if (document.visibilityState === "visible") {
        void reportPushPresence(socket);
    } else {
        clearPushPresence(socket);
    }
});

window.setInterval(() => {
    void reportPushPresence(window.notificationSocket);
}, 10_000);
