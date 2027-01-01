'use strict';
const CACHE='noc-atlas-1.0.0-stable-responsive-premium-phone-final-20261128-signal-master-r10-statistics-deepblue-adaptive-rtt-native-20261209-portrait-capture-gui-fluid-route-clean-20261213-audit-20261231';
const STATIC=['/','/index.html','/style.css','/app.js','/manifest.webmanifest','/vendor/qrcode-local.js','/icons/noc-192.svg','/icons/noc-512.svg'];
const STATIC_PATHS=new Set(STATIC);
self.addEventListener('install',event=>{event.waitUntil(caches.open(CACHE).then(c=>c.addAll(STATIC)).catch(()=>null));self.skipWaiting();});
self.addEventListener('activate',event=>{event.waitUntil(caches.keys().then(keys=>Promise.all(keys.filter(k=>k!==CACHE&&(k.startsWith('noc-material-pro-')||k.startsWith('noc-atlas-'))).map(k=>caches.delete(k)))));self.clients.claim();});
self.addEventListener('fetch',event=>{
  const req=event.request;
  if(req.method!=='GET') return;
  const url=new URL(req.url);
  // Cache only the exact, explicit static allowlist. Never cache requests with
  // query parameters, API calls or arbitrary navigation URLs. URL fragments are
  // not part of HTTP requests, but this guard also protects old query-based URLs.
  if(url.origin!==self.location.origin||url.pathname.startsWith('/api/')||url.search||!STATIC_PATHS.has(url.pathname)) return;
  event.respondWith(fetch(req).then(res=>{if(res&&res.ok){const copy=res.clone();caches.open(CACHE).then(c=>c.put(req,copy));}return res;}).catch(()=>caches.match(req).then(cached=>cached||(req.mode==='navigate'?caches.match('/index.html'):undefined))));
});
