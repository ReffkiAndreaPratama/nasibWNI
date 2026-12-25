/* Service worker ringan: hanya aset statis & gambar publik.
   DILARANG meng-cache /api/v1/* yang berisi data privat (AGENTS.md §8.2). */
const CACHE = 'nasibwni-static-v1';
const STATIC_PREFIXES = ['/_next/static/', '/api/v1/media/', '/icon-', '/manifest.webmanifest'];

self.addEventListener('install', (event) => {
  self.skipWaiting();
  event.waitUntil(caches.open(CACHE).then((c) => c.addAll(['/manifest.webmanifest', '/icon-192.png'])));
});

self.addEventListener('activate', (event) => {
  event.waitUntil(
    caches.keys().then((keys) => Promise.all(keys.filter((k) => k !== CACHE).map((k) => caches.delete(k))))
      .then(() => self.clients.claim()),
  );
});

self.addEventListener('fetch', (event) => {
  const { request } = event;
  if (request.method !== 'GET') return;
  const url = new URL(request.url);
  if (url.origin !== self.location.origin) return;

  const isStatic = STATIC_PREFIXES.some((prefix) => url.pathname.startsWith(prefix));
  if (isStatic) {
    event.respondWith(
      caches.match(request).then((cached) =>
        cached || fetch(request).then((response) => {
          if (response.ok) {
            const copy = response.clone();
            void caches.open(CACHE).then((c) => c.put(request, copy));
          }
          return response;
        }),
      ),
    );
    return;
  }

  // HTML & seluruh API privat: selalu jaringan (network-only)
});
