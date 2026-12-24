// Stores only static files. Pages and their data always come from the network and are never cached.
const CACHE = 'static-v1';
const OFFLINE = '/offline.html';

self.addEventListener('install', (event) => {
    event.waitUntil(
        caches
            .open(CACHE)
            .then((cache) => cache.add(new Request(OFFLINE, { cache: 'reload' })))
            .then(() => self.skipWaiting()),
    );
});

self.addEventListener('activate', (event) => {
    event.waitUntil(
        caches
            .keys()
            .then((names) => Promise.all(names.filter((name) => name !== CACHE).map((name) => caches.delete(name))))
            .then(() => self.clients.claim()),
    );
});

self.addEventListener('fetch', (event) => {
    const { request } = event;
    const url = new URL(request.url);
    if (request.method !== 'GET' || url.origin !== self.location.origin) return;
    if (request.mode === 'navigate') {
        event.respondWith(fetch(request).catch(() => caches.match(OFFLINE)));
    } else if (url.pathname.startsWith('/build/assets/')) {
        event.respondWith(cacheFirst(event, request));
    }
});

async function cacheFirst(event, request) {
    const cache = await caches.open(CACHE);
    const cached = await cache.match(request);
    if (cached) return cached;
    const response = await fetch(request);
    if (response.ok) event.waitUntil(cache.put(request, response.clone()).then(() => trim(cache)));
    return response;
}

async function trim(cache) {
    const keys = await cache.keys();
    const assets = keys.filter((request) => new URL(request.url).pathname !== OFFLINE);
    await Promise.all(assets.slice(0, -120).map((request) => cache.delete(request)));
}
