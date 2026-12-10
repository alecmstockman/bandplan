const CACHE_NAME = "bandplan-v2";

const STATIC_ASSETS = [
  "/static/manifest.webmanifest",
  "/static/images/icons/icon-192.png",
  "/static/images/icons/icon-512.png",
  "/static/images/icons/apple-touch-icon.png"
];

self.addEventListener("install", (event) => {
  event.waitUntil(
    caches
      .open(CACHE_NAME)
      .then((cache) => cache.addAll(STATIC_ASSETS))
      .then(() => self.skipWaiting())
  );
});

self.addEventListener("activate", (event) => {
  event.waitUntil(
    caches
      .keys()
      .then((cacheNames) => Promise.all(
        cacheNames
          .filter((name) => name !== CACHE_NAME)
          .map((name) => caches.delete(name))
      ))
      .then(() => self.clients.claim())
  );
});

self.addEventListener("push", (event) => {
  let data = {};

  try {
    data = event.data?.json() ?? {};
  } catch {
    data.body = event.data?.text() ?? "You have a notification.";
  }

  event.waitUntil(
    self.registration.showNotification(data.title ?? "BandPlan", {
      body: data.body ?? "You have a notification.",
      icon: "/static/images/icons/icon-192.png",
      data: {
        url: data.url ?? "/notifications",
      },
    })
  );
});

self.addEventListener("notificationclick", (event) => {
    console.info("[BandPlan push] Notification clicked", {
        url: event.notification.data?.url,
        origin: self.location.origin,
        worker: self.location.href,
    });
    event.notification.close();

    let stage = "resolve-target";
    event.waitUntil((async () => {
        const target = new URL(
            event.notification.data?.url ?? "/notifications",
            self.location.origin
        );
        console.info("[BandPlan push] Target resolved", { url: target.href });

        if (target.origin !== self.location.origin) {
            console.warn("[BandPlan push] Blocked cross-origin target", {
                url: target.href,
            });
            return;
        }

        stage = "find-windows";
        const windows = await self.clients.matchAll({
            type: "window",
            includeUncontrolled: true,
        });
        console.info("[BandPlan push] Windows found", {
            count: windows.length,
            windows: windows.map((client) => ({
                id: client.id,
                url: client.url,
                focused: client.focused,
                visibilityState: client.visibilityState,
            })),
        });

        for (const client of windows) {
            if (new URL(client.url).origin !== target.origin) {
                continue;
            }

            try {
                console.info("[BandPlan push] Navigating existing window", {
                    id: client.id,
                    url: target.href,
                });
                const navigated = await client.navigate(target.href);
                if (navigated) {
                    await navigated.focus();
                    console.info("[BandPlan push] Existing window navigated and focused", {
                        id: navigated.id,
                        url: navigated.url,
                    });
                    return;
                }
                console.warn("[BandPlan push] Existing window navigation returned no client", {
                    id: client.id,
                });
            } catch (error) {
                console.warn("[BandPlan push] Existing window navigation or focus failed", {
                    id: client.id,
                    name: error.name,
                    message: error.message,
                });
                // Try another window, then fall back to opening one.
            }
        }

        stage = "open-window";
        console.info("[BandPlan push] Opening new window", { url: target.href });
        const opened = await self.clients.openWindow(target.href);
        if (opened) {
            console.info("[BandPlan push] New window opened", {
                id: opened.id,
                url: opened.url,
            });
        } else {
            console.warn("[BandPlan push] openWindow returned no client", {
                url: target.href,
            });
        }
    })().catch((error) => {
        console.error("[BandPlan push] Notification click failed", {
            stage,
            name: error.name,
            message: error.message,
            stack: error.stack,
        });
    }));
});

