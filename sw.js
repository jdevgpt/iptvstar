// IPTVStar - cambia VERSION en cada actualización para que salga el aviso
const VERSION='iptvstar-v5';
const SHELL=['./','index.html','manifest.webmanifest','icon.svg','icon-192.png','icon-512.png',
 'https://cdnjs.cloudflare.com/ajax/libs/hls.js/1.5.13/hls.min.js',
 'https://cdn.jsdelivr.net/npm/mpegts.js@1.7.3/dist/mpegts.js'];
self.addEventListener('install',e=>e.waitUntil(caches.open(VERSION).then(c=>Promise.all(SHELL.map(u=>c.add(u).catch(()=>{}))))));
self.addEventListener('activate',e=>e.waitUntil(caches.keys().then(ks=>Promise.all(ks.filter(k=>k!==VERSION).map(k=>caches.delete(k)))).then(()=>self.clients.claim())));
self.addEventListener('message',e=>{if(e.data==='skip')self.skipWaiting()});
self.addEventListener('fetch',e=>{
  if(e.request.method!=='GET')return;
  const u=e.request.url;
  // Solo la app: nunca listas ni canales
  if(!SHELL.some(s=>u===new URL(s,self.registration.scope).href))return;
  e.respondWith(caches.match(e.request).then(r=>r||fetch(e.request)));
});
