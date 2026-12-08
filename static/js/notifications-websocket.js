
let notificationReconnectAttempts = 0;
let notificationReconnectTimer = null;
let notificationPageActive = true;
const reportedPushEndpoints = new WeakMap();

async function getExistingPushEndpoint() {
    if (!("serviceWorker" in navigator) || !("PushManager" in window)) {
        return null;
    }

    const registration = await navigator.serviceWorker.ready;
    const subscription = await registration.pushManager.getSubscription();

    return subscription?.endpoint ?? null;
}

function sendPushPresence(socket, endpoint, visible) {
    if (socket?.readyState !== WebSocket.OPEN) {
        return;
    }

    socket.send(JSON.stringify({ type: "push_presence", endpoint, visible }));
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
        return;
    }

    try {
        const endpoint = await getExistingPushEndpoint();

        if (!notificationPageActive || document.visibilityState !== "visible") {
            return;
        }

        if (endpoint) {
            sendPushPresence(socket, endpoint, true);
        } else {
            clearPushPresence(socket);
        }
    } catch (error) {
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
        notificationReconnectAttempts = 0;

        if (notificationReconnectTimer) {
            window.clearTimeout(notificationReconnectTimer);
            notificationReconnectTimer = null;
        }

        await reportPushPresence(socket);
    });

    socket.addEventListener("message", handleIncomingNotification);

    socket.addEventListener("close", () => {
        if (notificationPageActive && window.notificationSocket === socket) {
            scheduleNotificationReconnect();
        }
    });

    socket.addEventListener("error", (error) => {
        console.error("Notification WebSocket error:", error);
    });

    return socket;
}

if (document.getElementById("notification-box")) {
    window.notificationSocket = connectNotificationWebSocket();
}

window.addEventListener("pagehide", () => {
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
    notificationPageActive = true;

    if (event.persisted && document.getElementById("notification-box")) {
        window.notificationSocket = connectNotificationWebSocket();
    }
});

document.addEventListener("visibilitychange", () => {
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
