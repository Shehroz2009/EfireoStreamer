/* EfireoStreamer service worker: network-first app-shell cache for offline fallback.
   API, WebSocket, media streams, HLS, SSE, /control and /requests are never cached. */
var CACHE = "efireostreamer-shell-v2";
var SHELL = ["/", "/assets/styles.css", "/assets/app.js", "/manifest.webmanifest", "/assets/icon-192.png"];

self.addEventListener("install", function (event) {
  event.waitUntil(
    caches.open(CACHE).then(function (cache) {
      return cache.addAll(SHELL);
    }).then(function () {
      return self.skipWaiting();
    })
  );
});

self.addEventListener("activate", function (event) {
  event.waitUntil(
    caches.keys().then(function (keys) {
      return Promise.all(
        keys.filter(function (k) { return k !== CACHE; }).map(function (k) { return caches.delete(k); })
      );
    }).then(function () {
      return self.clients.claim();
    })
  );
});

self.addEventListener("fetch", function (event) {
  var req = event.request;
  if (req.method !== "GET") return;
  var url = new URL(req.url);
  if (url.origin !== self.location.origin) return;

  var path = url.pathname;
  // Never intercept live endpoints or role-protected pages.
  if (
    path.indexOf("/api/") === 0 ||
    path.indexOf("/stream/") === 0 ||
    path.indexOf("/hls/") === 0 ||
    path === "/audio" ||
    path === "/ws" ||
    path === "/control" ||
    path.indexOf("/control/") === 0 ||
    path === "/requests" ||
    path.indexOf("/requests/") === 0
  ) {
    return;
  }

  // Network-first so clients always receive updated app code after server upgrades.
  event.respondWith(
    fetch(req).then(function (res) {
      if (res && res.status === 200) {
        var copy = res.clone();
        caches.open(CACHE).then(function (cache) {
          cache.put(req, copy);
        }).catch(function () {});
      }
      return res;
    }).catch(function () {
      return caches.match(req).then(function (hit) {
        return hit || caches.match("/");
      });
    })
  );
});
