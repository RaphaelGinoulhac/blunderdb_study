// Fresh files when the network answers quickly, the last saved copy otherwise.
const CACHE = 'quiz';
const FILES = ['./', 'app.js', 'app.css', 'quiz.json', 'manifest.webmanifest', 'icon-180.png', 'icon-512.png'];
const NETWORK_TIMEOUT_MS = 3000;

self.addEventListener('install', (event) => {
    self.skipWaiting();
    event.waitUntil(caches.open(CACHE).then((cache) => cache.addAll(FILES)));
});

self.addEventListener('activate', (event) => event.waitUntil(self.clients.claim()));

self.addEventListener('fetch', (event) => {
    if (event.request.method !== 'GET') return;
    if (new URL(event.request.url).origin !== self.location.origin) return;
    const fresh = fetchAndSave(event.request);
    event.waitUntil(fresh.catch(() => {})); // a slow answer still updates the copy for next time
    event.respondWith(respond(event.request, fresh));
});

async function fetchAndSave(request) {
    const response = await fetch(request.url, { cache: 'no-cache' });
    if (!response.ok) throw new Error(`HTTP ${response.status}`);
    const cache = await caches.open(CACHE);
    await cache.put(request.url, response.clone());
    return response;
}

async function respond(request, fresh) {
    const saved = await caches.match(request.url);
    if (!saved) return fresh;
    const timeout = new Promise((resolve) => setTimeout(() => resolve(saved), NETWORK_TIMEOUT_MS));
    return Promise.race([fresh.catch(() => saved), timeout]);
}
